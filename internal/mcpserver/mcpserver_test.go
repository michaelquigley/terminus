package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/michaelquigley/terminus/internal/broker"
	"github.com/michaelquigley/terminus/internal/changeset"
	"github.com/michaelquigley/terminus/internal/coverage"
	"github.com/michaelquigley/terminus/internal/errs"
	"github.com/michaelquigley/terminus/internal/monitor"
	"github.com/michaelquigley/terminus/internal/report"
	"github.com/michaelquigley/theharnessbody/reviewer"
	"github.com/michaelquigley/theharnessbody/reviewer/dummy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func dummyBroker(t *testing.T) *broker.Broker {
	t.Helper()
	return broker.New(broker.Options{
		LogDestination: t.TempDir(),
		Reviewer:       dummy.New(dummy.Options{Raw: json.RawMessage(`{"summary":"x","findings":[]}`)}),
		ReviewerInfo:   broker.ReviewerInfo{Name: "dummy", Impl: "dummy"},
	})
}

func dialMCP(t *testing.T, b *broker.Broker, extra ...func(*mcp.Server)) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	server, err := New(b)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	for _, add := range extra {
		add(server)
	}
	if _, err := server.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	cs, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// structuredContent unwraps a tool result's StructuredContent to the dd map it
// round-tripped to, so tests assert the real wire shape rather than a Go DTO.
func structuredContent(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("structured content is %T, want map[string]any", res.StructuredContent)
	}
	return m
}

// a test-only tool registered through the shared adapter over the audit DTO and
// schema. it exists before the stage-3 audit service so the requested-empty
// versus omitted coverage_map behavior is pinned through a real MCP connection.
type probeInput struct {
	IncludeMap bool
}

func probeAuditTool() tool[probeInput, report.AuditResponse] {
	return tool[probeInput, report.AuditResponse]{
		name:        "probe_audit",
		description: "test-only: exercises the shared dd adapter over the audit DTO",
		input:       objSchema(map[string]*jsonschema.Schema{"include_map": boolSchema()}),
		output:      auditResponseSchema,
		run: func(_ context.Context, in probeInput) (report.AuditResponse, error) {
			a := coverage.Assessment{
				Assessed:       true,
				FileCounts:     coverage.FileCounts{Total: 1, Uncovered: 1},
				LocalQualities: []coverage.QualityRef{},
				UncoveredFiles: []string{"a.go"},
				Exclusions:     []coverage.Exclusion{},
			}
			if in.IncludeMap {
				a.FileDetails = []coverage.FileDetail{}
			}
			return *report.AuditResponseFrom("probe", "rubric", a, in.IncludeMap), nil
		},
	}
}

func TestProbeAuditMapPresenceThroughMCP(t *testing.T) {
	cs := dialMCP(t, dummyBroker(t), func(s *mcp.Server) {
		if err := register(s, probeAuditTool()); err != nil {
			panic(err)
		}
	})

	// unrequested map: absent entirely, not null.
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "probe_audit"})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected error: %+v", res)
	}
	m := structuredContent(t, res)
	if _, present := m["coverage_map"]; present {
		t.Fatalf("unrequested coverage_map must be absent, got %#v", m["coverage_map"])
	}
	// required audit fields survive with exact snake_case keys.
	for _, k := range []string{"project", "rubric", "file_scope", "coverage", "dead_patterns"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("audit response missing %q: %#v", k, m)
		}
	}
	if m["file_scope"] != report.FileScopeFull {
		t.Fatalf("file_scope = %v", m["file_scope"])
	}

	// requested map over an empty tree: an empty array, never omitted or null.
	res2, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "probe_audit",
		Arguments: map[string]any{"include_map": true},
	})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if res2.IsError {
		t.Fatalf("unexpected error: %+v", res2)
	}
	m2 := structuredContent(t, res2)
	cm, ok := m2["coverage_map"].([]any)
	if !ok {
		t.Fatalf("requested coverage_map must be present, got %#v", m2["coverage_map"])
	}
	if len(cm) != 0 {
		t.Fatalf("requested-empty coverage_map = %#v, want []", cm)
	}
}

// schema discovery through a real connection: tools/list exposes the tools with
// their explicit input and output schemas.
func TestToolDiscoveryThroughMCP(t *testing.T) {
	cs := dialMCP(t, dummyBroker(t))
	list, err := cs.ListTools(context.Background(), &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	byName := map[string]*mcp.Tool{}
	for _, tl := range list.Tools {
		byName[tl.Name] = tl
	}
	start, ok := byName["start_review"]
	if !ok || start.InputSchema == nil || start.OutputSchema == nil {
		t.Fatalf("start_review missing or without schemas: %#v", byName["start_review"])
	}
	collect, ok := byName["collect_review"]
	if !ok || collect.InputSchema == nil || collect.OutputSchema == nil {
		t.Fatalf("collect_review missing or without schemas: %#v", byName["collect_review"])
	}
	audit, ok := byName["audit_coverage"]
	if !ok || audit.InputSchema == nil || audit.OutputSchema == nil {
		t.Fatalf("audit_coverage missing or without schemas: %#v", byName["audit_coverage"])
	}
	if audit.Annotations == nil || !audit.Annotations.ReadOnlyHint || audit.Annotations.DestructiveHint == nil || *audit.Annotations.DestructiveHint {
		t.Fatalf("audit annotations = %#v", audit.Annotations)
	}
	if !strings.Contains(audit.Description, "include_map") || !strings.Contains(audit.Description, "read-only") {
		t.Fatalf("audit description does not expose map/read-only contract: %q", audit.Description)
	}
	auditInput := audit.InputSchema.(map[string]any)
	auditProps := auditInput["properties"].(map[string]any)
	if _, ok := auditProps["include_map"]; !ok {
		t.Fatalf("audit input schema missing include_map: %#v", auditProps)
	}
	if required, ok := auditInput["required"].([]any); !ok || len(required) != 1 || required[0] != "repo_path" {
		t.Fatalf("audit required fields = %#v", auditInput["required"])
	}
	auditOutput := audit.OutputSchema.(map[string]any)
	outputProps := auditOutput["properties"].(map[string]any)
	for _, field := range []string{"coverage", "dead_patterns", "coverage_map"} {
		if _, ok := outputProps[field]; !ok {
			t.Fatalf("audit output schema missing %q: %#v", field, outputProps)
		}
	}
	// the start_review input schema advertises repo_path and the ad-hoc fields.
	inputObj, ok := start.InputSchema.(map[string]any)
	if !ok {
		t.Fatalf("start input schema is %T", start.InputSchema)
	}
	props, _ := inputObj["properties"].(map[string]any)
	for _, k := range []string{"repo_path", "changeset_kind", "rubric", "qualities", "qualities_blocking"} {
		if _, ok := props[k]; !ok {
			t.Fatalf("start input schema missing %q: %#v", k, props)
		}
	}

	// the success schemas are closed, so their members and required lists are
	// the client contract. the retired workflow fields must be gone from both.
	startOutput := start.OutputSchema.(map[string]any)
	startFields := []string{"monitor_command", "project", "review_id", "reviewer", "started_at", "state", "status_path"}
	assertSchemaMembers(t, "start_review", startOutput, startFields, startFields)

	collectOutput := collect.OutputSchema.(map[string]any)
	reviewSchema, ok := collectOutput["properties"].(map[string]any)["review"].(map[string]any)
	if !ok {
		t.Fatalf("collect output schema missing review: %#v", collectOutput)
	}
	assertSchemaMembers(t, "collect_review review", reviewSchema,
		[]string{"clean", "coverage", "excluded_qualities", "findings", "log_path", "next_finding", "project", "prompt_path", "qualities_selected", "raw", "review_id", "reviewer_name", "rubric", "state", "summary", "verdict"},
		[]string{"clean", "findings", "log_path", "project", "prompt_path", "qualities_selected", "review_id", "reviewer_name", "state", "summary", "verdict"})

	// descriptions state what a tool does. what happens next is between the
	// calling agent and its operator, so these directives must not return.
	for _, name := range []string{"start_review", "collect_review", "audit_coverage"} {
		description := strings.ToLower(byName[name].Description)
		for _, directive := range []string{
			"tell the user", "use the returned", "then call", "monitor instead", "use audit_coverage",
			"use the map", "use the evidence", "propose", "rerun", "one at a time", "until the user",
		} {
			if strings.Contains(description, directive) {
				t.Errorf("%s description directs the caller with %q: %q", name, directive, byName[name].Description)
			}
		}
	}
}

func assertSchemaMembers(t *testing.T, name string, schema map[string]any, properties []string, required []string) {
	t.Helper()
	var gotProperties []string
	for k := range schema["properties"].(map[string]any) {
		gotProperties = append(gotProperties, k)
	}
	sort.Strings(gotProperties)
	if !reflect.DeepEqual(gotProperties, properties) {
		t.Errorf("%s properties = %v, want %v", name, gotProperties, properties)
	}
	var gotRequired []string
	for _, k := range schema["required"].([]any) {
		gotRequired = append(gotRequired, k.(string))
	}
	sort.Strings(gotRequired)
	if !reflect.DeepEqual(gotRequired, required) {
		t.Errorf("%s required = %v, want %v", name, gotRequired, required)
	}
}

func TestAuditCoverageThroughMCP(t *testing.T) {
	repo := initGitRepo(t)
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "initial")
	canonRoot := fixtureCanon(t, filepath.Base(repo))
	cs := dialMCP(t, broker.New(broker.Options{CanonPath: canonRoot}))

	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "audit_coverage", Arguments: map[string]any{"repo_path": repo, "include_map": true}})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("audit returned tool error: %#v", res.StructuredContent)
	}
	out := structuredContent(t, res)
	if out["project"] != filepath.Base(repo) || out["rubric"] != "rubric" || out["file_scope"] != "full" {
		t.Fatalf("audit identity = %#v", out)
	}
	coverage := out["coverage"].(map[string]any)
	counts := coverage["file_counts"].(map[string]any)
	if fmt.Sprint(counts["total"]) != "1" || fmt.Sprint(counts["uncovered"]) != "1" {
		t.Fatalf("audit coverage = %#v", coverage)
	}
	if groups, ok := out["coverage_map"].([]any); !ok || len(groups) != 1 {
		t.Fatalf("audit coverage_map = %#v", out["coverage_map"])
	}
	if dead, ok := out["dead_patterns"].([]any); !ok || len(dead) != 0 {
		t.Fatalf("audit dead_patterns = %#v", out["dead_patterns"])
	}

	withoutMap, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "audit_coverage", Arguments: map[string]any{"repo_path": repo}})
	if err != nil || withoutMap.IsError {
		t.Fatalf("audit without map: err=%v result=%#v", err, withoutMap)
	}
	if _, present := structuredContent(t, withoutMap)["coverage_map"]; present {
		t.Fatal("unrequested coverage_map must be omitted")
	}

	emptyRepo := initGitRepo(t)
	git(t, emptyRepo, "commit", "--allow-empty", "-m", "initial")
	emptyCS := dialMCP(t, broker.New(broker.Options{CanonPath: fixtureCanon(t, filepath.Base(emptyRepo))}))
	emptyMap, err := emptyCS.CallTool(context.Background(), &mcp.CallToolParams{Name: "audit_coverage", Arguments: map[string]any{"repo_path": emptyRepo, "include_map": true}})
	if err != nil || emptyMap.IsError {
		t.Fatalf("empty audit map: err=%v result=%#v", err, emptyMap)
	}
	if groups, ok := structuredContent(t, emptyMap)["coverage_map"].([]any); !ok || len(groups) != 0 {
		t.Fatalf("requested empty coverage_map = %#v, want []", structuredContent(t, emptyMap)["coverage_map"])
	}
	if dead, ok := structuredContent(t, emptyMap)["dead_patterns"].([]any); !ok || len(dead) != 0 {
		t.Fatalf("general-only rubric on an empty tree: dead_patterns = %#v, want []", structuredContent(t, emptyMap)["dead_patterns"])
	}

	bad, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "audit_coverage", Arguments: map[string]any{"repo_path": t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}
	if !bad.IsError {
		t.Fatalf("invalid repo returned success: %#v", bad.StructuredContent)
	}
	envelope := structuredContent(t, bad)
	inner := envelope["error"].(map[string]any)
	if inner["code"] != errs.CodeUserError || len(envelope) != 1 {
		t.Fatalf("audit error envelope = %#v", envelope)
	}
}

// input validation runs against the decoded map before any defaulting or
// binding: a wrong type and an unknown field each fail as user_error.
func TestInputValidationThroughMCP(t *testing.T) {
	cs := dialMCP(t, dummyBroker(t))

	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "start_review",
		Arguments: map[string]any{"repo_path": 123},
	})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected a tool error for a non-string repo_path")
	}
	m := structuredContent(t, res)
	if m["error"].(map[string]any)["code"] != errs.CodeUserError {
		t.Fatalf("expected user_error, got %#v", m["error"])
	}

	res2, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "start_review",
		Arguments: map[string]any{"repo_path": ".", "bogus": true},
	})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !res2.IsError {
		t.Fatal("expected a tool error for an unknown field")
	}
	m2 := structuredContent(t, res2)
	if m2["error"].(map[string]any)["code"] != errs.CodeUserError {
		t.Fatalf("expected user_error for unknown field, got %#v", m2["error"])
	}
}

// a classified service error (unknown review) flows back as an IsError tool
// result with the exact dd-unbound {error:{code,message,details}} envelope.
func TestStructuredErrorThroughMCP(t *testing.T) {
	cs := dialMCP(t, dummyBroker(t))
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "collect_review",
		Arguments: map[string]any{"review_id": "nope"},
	})
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError result for unknown review_id")
	}
	m := structuredContent(t, res)
	inner, ok := m["error"].(map[string]any)
	if !ok {
		t.Fatalf("error envelope missing: %#v", m)
	}
	if inner["code"] != errs.CodeNotFound {
		t.Fatalf("code = %v, want not_found", inner["code"])
	}
	if _, ok := inner["message"]; !ok {
		t.Fatalf("message missing: %#v", inner)
	}
	if _, ok := inner["details"]; !ok {
		t.Fatalf("details missing: %#v", inner)
	}
}

// a real review collected over MCP returns a dd-unbound map whose raw reviewer
// output is a nested object (not a byte array), whose collections are arrays
// (never null), and whose keys are exact snake_case.
func TestReviewCollectThroughMCP(t *testing.T) {
	repo := initGitRepo(t)
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "initial")
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n\nfunc main() {}\n")

	canonRoot := fixtureCanon(t, filepath.Base(repo))
	raw := json.RawMessage(`{"summary":"one finding","findings":[{"id":"f1","quality":"df-logging","file":"main.go","lines":"1","claim":"c","rationale":"r","suggestion":null}]}`)
	b := broker.New(broker.Options{
		LogDestination: t.TempDir(),
		CanonPath:      canonRoot,
		Reviewer:       dummy.New(dummy.Options{Raw: raw}),
		ReviewerInfo:   broker.ReviewerInfo{Name: "dummy", Impl: "dummy"},
	})

	cs := dialMCP(t, b)
	startRes, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "start_review",
		Arguments: map[string]any{"repo_path": repo},
	})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if startRes.IsError {
		t.Fatalf("start error: %+v", startRes)
	}
	startMap := successContent(t, startRes)
	reviewID, _ := startMap["review_id"].(string)
	if reviewID == "" {
		t.Fatalf("start response missing review_id: %#v", startMap)
	}

	collectMap := successContent(t, collectWhenDone(t, cs, reviewID))
	review, ok := collectMap["review"].(map[string]any)
	if !ok {
		t.Fatalf("collect response missing review object: %#v", collectMap)
	}
	// raw reviewer output is a nested object, not a number array.
	ra, ok := review["raw"].(map[string]any)
	if !ok {
		t.Fatalf("raw is %T, want nested object", review["raw"])
	}
	if ra["summary"] != "one finding" {
		t.Fatalf("raw summary = %v", ra["summary"])
	}
	// findings is a non-empty array.
	if fs, ok := review["findings"].([]any); !ok || len(fs) != 1 {
		t.Fatalf("findings = %#v, want one finding", review["findings"])
	}
	// excluded_qualities was omitted when empty before the dd migration; the
	// restored +omitempty keeps historical and new records on the same rule.
	if _, present := review["excluded_qualities"]; present {
		t.Fatalf("empty excluded_qualities must be absent: %#v", review["excluded_qualities"])
	}
	// the single-review branch omits the list branch: presence distinguishes them.
	if _, present := collectMap["reviews"]; present {
		t.Fatalf("collect branch must omit reviews: %#v", collectMap["reviews"])
	}

	// the list branch (no review_id) is the mirror image: reviews present,
	// review absent.
	listRes, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "collect_review"})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if listRes.IsError {
		t.Fatalf("list error: %+v", listRes)
	}
	listMap := successContent(t, listRes)
	if _, present := listMap["review"]; present {
		t.Fatalf("list branch must omit review: %#v", listMap)
	}
	ls, ok := listMap["reviews"].([]any)
	if !ok || len(ls) != 1 {
		t.Fatalf("list branch reviews = %#v, want the one completed review", listMap["reviews"])
	}

	coverage, ok := review["coverage"].(map[string]any)
	if !ok {
		t.Fatalf("review coverage = %#v, want an object", review["coverage"])
	}
	if coverage["assessed"] != true {
		t.Fatalf("review coverage assessed = %#v, want true", coverage["assessed"])
	}
	counts, ok := coverage["file_counts"].(map[string]any)
	if !ok || fmt.Sprint(counts["total"]) != "1" || fmt.Sprint(counts["uncovered"]) != "1" {
		t.Fatalf("review coverage counts = %#v", coverage["file_counts"])
	}
	if files, ok := coverage["uncovered_files"].([]any); !ok || len(files) != 1 || files[0] != "main.go" {
		t.Fatalf("review uncovered files = %#v", coverage["uncovered_files"])
	}
	for _, field := range []string{"local_qualities", "exclusions"} {
		if values, ok := coverage[field].([]any); !ok || values == nil {
			t.Fatalf("review coverage %s = %#v, want an array", field, coverage[field])
		}
	}
}

// successContent returns a success result's structured content after checking
// that the text content carries the same data, since clients may read either.
func successContent(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %#v", res.StructuredContent)
	}
	structured := structuredContent(t, res)
	if len(res.Content) != 1 {
		t.Fatalf("content = %#v, want one text item", res.Content)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content is %T, want text", res.Content[0])
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(text.Text), &parsed); err != nil {
		t.Fatalf("success text is not JSON: %v (%s)", err, text.Text)
	}
	if !reflect.DeepEqual(parsed, structured) {
		t.Fatalf("success text and structured content differ:\n text: %#v\n structured: %#v", parsed, structured)
	}
	return structured
}

// collectWhenDone polls collect_review until the review completes.
func collectWhenDone(t *testing.T, cs *mcp.ClientSession, reviewID string) *mcp.CallToolResult {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
			Name:      "collect_review",
			Arguments: map[string]any{"review_id": reviewID},
		})
		if err != nil {
			t.Fatalf("collect: %v", err)
		}
		if !res.IsError {
			return res
		}
		if code := collectErrorCode(res); code != errs.CodeConflict || time.Now().After(deadline) {
			t.Fatalf("collect failed: %#v", res.StructuredContent)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// a review reads the same whether it is collected from the broker that ran it
// or from its record through a new one, and neither tells the caller what to
// do next. a reviewer's own suggestion is not terminus's instruction, so it
// survives verbatim.
func TestReviewResultsThroughMCP(t *testing.T) {
	const suggestion = "stop and ask the user before rerunning the review"
	const advisory = `{"id":"a1","quality":"style","file":"main.go","lines":"1","claim":"c","rationale":"r","suggestion":"` + suggestion + `"}`
	const blocker = `{"id":"b1","quality":"df-logging","file":"main.go","lines":"3","claim":"c","rationale":"r","suggestion":null}`
	cases := []struct {
		name     string
		findings string
		verdict  string
		order    []string
	}{
		{name: "advisory before blocker", findings: advisory + "," + blocker, verdict: broker.VerdictNotClean, order: []string{"b1", "a1"}},
		{name: "advisory only", findings: advisory, verdict: broker.VerdictClean, order: []string{"a1"}},
		{name: "no findings", verdict: broker.VerdictClean, order: []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := initGitRepo(t)
			project := filepath.Base(repo)
			git(t, repo, "commit", "--allow-empty", "-m", "initial")
			writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
			writeFile(t, filepath.Join(repo, "docs", "notes.md"), "notes\n")

			opts := broker.Options{
				LogDestination: t.TempDir(),
				CanonPath:      resultsCanon(t, project),
				Reviewer:       dummy.New(dummy.Options{Raw: json.RawMessage(`{"summary":"s","findings":[` + c.findings + `]}`)}),
				ReviewerInfo:   broker.ReviewerInfo{Name: "dummy", Impl: "dummy"},
			}
			cs := dialMCP(t, broker.New(opts))
			startRes, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "start_review", Arguments: map[string]any{"repo_path": repo}})
			if err != nil {
				t.Fatalf("start: %v", err)
			}
			start := successContent(t, startRes)
			if _, present := start["next_action"]; present {
				t.Fatalf("start response carries next_action: %#v", start)
			}
			reviewID := start["review_id"].(string)
			if want := "terminus monitor --project " + project + " --wait " + reviewID; start["monitor_command"] != want {
				t.Fatalf("monitor_command = %q, want %q", start["monitor_command"], want)
			}

			live := successContent(t, collectWhenDone(t, cs, reviewID))
			disk := successContent(t, collectWhenDone(t, dialMCP(t, broker.New(opts)), reviewID))
			if !reflect.DeepEqual(live, disk) {
				t.Fatalf("collection differs by source:\n live: %#v\n disk: %#v", live, disk)
			}

			review := live["review"].(map[string]any)
			if _, present := review["guidance"]; present {
				t.Fatalf("review carries guidance: %#v", review)
			}
			if review["verdict"] != c.verdict || review["clean"] != (c.verdict == broker.VerdictClean) {
				t.Fatalf("verdict = %v, clean = %v, want %v", review["verdict"], review["clean"], c.verdict)
			}
			findings, ok := review["findings"].([]any)
			if !ok {
				t.Fatalf("findings = %#v, want an array", review["findings"])
			}
			order := []string{}
			for _, f := range findings {
				order = append(order, f.(map[string]any)["id"].(string))
			}
			if !reflect.DeepEqual(order, c.order) {
				t.Fatalf("finding order = %v, want %v", order, c.order)
			}
			next, present := review["next_finding"]
			if len(findings) == 0 {
				if present {
					t.Fatalf("next_finding without findings: %#v", next)
				}
			} else {
				if !reflect.DeepEqual(next, findings[0]) {
					t.Fatalf("next_finding = %#v, want %#v", next, findings[0])
				}
				// the advisory sorts last here but came first from the reviewer.
				if got := findings[len(findings)-1].(map[string]any)["suggestion"]; got != suggestion {
					t.Fatalf("finding suggestion = %#v", got)
				}
				rawFindings := review["raw"].(map[string]any)["findings"].([]any)
				if got := rawFindings[0].(map[string]any)["suggestion"]; got != suggestion {
					t.Fatalf("raw suggestion = %#v", got)
				}
			}

			if fmt.Sprint(review["qualities_selected"]) != "2" {
				t.Fatalf("qualities_selected = %v, want 2", review["qualities_selected"])
			}
			local := map[string]any{"id": "cmd-only", "ref": "projects/" + project + "/cmd-only"}
			if want := []any{map[string]any{"id": local["id"], "ref": local["ref"], "blocking": true}}; !reflect.DeepEqual(review["excluded_qualities"], want) {
				t.Fatalf("excluded_qualities = %#v, want %#v", review["excluded_qualities"], want)
			}
			wantCoverage := map[string]any{
				"assessed":        true,
				"file_counts":     map[string]any{"total": 2.0, "excluded": 1.0, "covered": 0.0, "uncovered": 1.0},
				"local_qualities": []any{local},
				"uncovered_files": []any{"main.go"},
				"exclusions":      []any{map[string]any{"pattern": "docs/**", "files": []any{"docs/notes.md"}}},
			}
			if !reflect.DeepEqual(review["coverage"], wantCoverage) {
				t.Fatalf("coverage = %#v, want %#v", review["coverage"], wantCoverage)
			}
		})
	}
}

// resultsCanon has a blocking and an advisory general quality, a local quality
// that reaches no fixture file, and a coverage exclusion.
func resultsCanon(t *testing.T, project string) string {
	t.Helper()
	root := fixtureCanon(t, project)
	writeFile(t, filepath.Join(root, "general", "style.md"), "---\nid: style\n---\n# style\n")
	writeFile(t, filepath.Join(root, "projects", project, "cmd-only.md"), "---\nid: cmd-only\nterritory:\n  - cmd/**\n---\n# cmd only\n")
	writeFile(t, filepath.Join(root, "projects", project, "rubric.yaml"), fmt.Sprintf(`project:
  repo: %q
qualities:
  - ref: go-conventions/df-logging
    blocking: true
  - ref: general/style
    blocking: false
  - ref: projects/%s/cmd-only
    blocking: true
coverage_exclusions:
  - docs/**
`, project, project))
	return root
}

type heldReviewer struct {
	release chan struct{}
}

func (r heldReviewer) Review(ctx context.Context, _ reviewer.ReviewRequest) (reviewer.ReviewResponse, error) {
	select {
	case <-r.release:
	case <-ctx.Done():
		return reviewer.ReviewResponse{}, ctx.Err()
	}
	return reviewer.ReviewResponse{Raw: json.RawMessage(`{"summary":"s","findings":[]}`)}, nil
}

// discovery points a caller at the conflict details to recover from collecting
// too early, so they must identify the run.
func TestCollectRunningReviewThroughMCP(t *testing.T) {
	repo := initGitRepo(t)
	git(t, repo, "commit", "--allow-empty", "-m", "initial")
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
	held := heldReviewer{release: make(chan struct{})}
	cs := dialMCP(t, broker.New(broker.Options{
		LogDestination: t.TempDir(),
		CanonPath:      fixtureCanon(t, filepath.Base(repo)),
		Reviewer:       held,
		ReviewerInfo:   broker.ReviewerInfo{Name: "held"},
	}))
	startRes, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "start_review", Arguments: map[string]any{"repo_path": repo}})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	start := successContent(t, startRes)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "collect_review", Arguments: map[string]any{"review_id": start["review_id"]}})
	close(held.release)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	if !res.IsError || collectErrorCode(res) != errs.CodeConflict {
		t.Fatalf("collecting a running review = %#v, want conflict", res.StructuredContent)
	}
	details := structuredContent(t, res)["error"].(map[string]any)["details"].(map[string]any)
	if details["review_id"] != start["review_id"] || details["status_path"] != start["status_path"] {
		t.Fatalf("conflict details = %#v, want the ids from %#v", details, start)
	}
	// let the background run finish writing before its log directory is removed.
	collectWhenDone(t, cs, start["review_id"].(string))
}

func collectErrorCode(res *mcp.CallToolResult) string {
	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		return ""
	}
	inner, ok := m["error"].(map[string]any)
	if !ok {
		return ""
	}
	code, _ := inner["code"].(string)
	return code
}

// the raw-reviewer-JSON passthrough is shared by disk and MCP: a result the
// broker wrote must collect identically from disk through a second broker.
func TestRawJSONSharedCodecRoundTrip(t *testing.T) {
	repo := initGitRepo(t)
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-m", "initial")
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n\nfunc main() {}\n")

	canonRoot := fixtureCanon(t, filepath.Base(repo))
	raw := json.RawMessage(`{"summary":"clean","findings":[]}`)
	opts := broker.Options{
		LogDestination: t.TempDir(),
		CanonPath:      canonRoot,
		Reviewer:       dummy.New(dummy.Options{Raw: raw}),
		ReviewerInfo:   broker.ReviewerInfo{Name: "dummy", Impl: "dummy"},
	}
	live, err := broker.New(opts).RunReview(context.Background(), broker.StartReviewRequest{RepoPath: repo, ChangesetKind: changeset.KindWorkingTree})
	if err != nil {
		t.Fatal(err)
	}
	// a second broker reads from disk through the shared report codec.
	got, err := broker.New(opts).CollectReview(context.Background(), broker.CollectReviewRequest{Project: live.Project, ReviewID: live.ReviewID})
	if err != nil {
		t.Fatalf("collect from disk: %v", err)
	}
	var liveRaw, gotRaw any
	if err := json.Unmarshal(live.Raw, &liveRaw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(got.Raw, &gotRaw); err != nil {
		t.Fatalf("disk Raw is not valid JSON: %v (%s)", err, got.Raw)
	}
	if !reflect.DeepEqual(liveRaw, gotRaw) {
		t.Fatalf("raw drifted through the shared codec:\n disk: %s\n live: %s", got.Raw, live.Raw)
	}
}

// the dd output of the success DTOs must validate against the declared schemas,
// so discovery, validation, and serialization cannot drift apart.
func TestSchemasAgreeWithDDOutput(t *testing.T) {
	cases := []struct {
		name   string
		out    any
		schema *jsonschema.Schema
	}{
		{
			name:   "audit",
			out:    &report.AuditResponse{Project: "p", Rubric: "rubric", FileScope: report.FileScopeFull, Coverage: &report.Coverage{Assessed: true, FileCounts: &report.FileCounts{Total: 1, Uncovered: 1}, LocalQualities: []report.QualityRef{}, UncoveredFiles: []string{"a.go"}, Exclusions: []report.Exclusion{}}, DeadPatterns: []report.DeadPattern{}},
			schema: auditResponseSchema,
		},
		{
			name:   "coverage-assessed",
			out:    &report.Coverage{Assessed: true, FileCounts: &report.FileCounts{Total: 2, Excluded: 1, Covered: 1}, LocalQualities: []report.QualityRef{{ID: "q", Ref: "projects/p/q"}}, UncoveredFiles: []string{"a.go"}, Exclusions: []report.Exclusion{{Pattern: "docs/**", Files: []string{"docs/x.md"}}}},
			schema: coverageSchema(),
		},
		{
			name:   "coverage-adhoc",
			out:    &report.Coverage{Assessed: false, Reason: "ad_hoc", LocalQualities: []report.QualityRef{}, UncoveredFiles: []string{}, Exclusions: []report.Exclusion{}},
			schema: coverageSchema(),
		},
		{
			name:   "review-summary",
			out:    &broker.ReviewSummary{ReviewID: "r1", Project: "p", State: "completed", ChangesetKind: "working-tree", StartedAt: "2026-01-01T00:00:00Z", StatusPath: "/s"},
			schema: reviewSummarySchema(),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			data, err := report.Unbind(c.out)
			if err != nil {
				t.Fatalf("unbind: %v", err)
			}
			r, err := resolveSchema(c.name, c.schema)
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			if verr := r.Validate(data); verr != nil {
				t.Fatalf("dd output failed its schema: %v\n%#v", verr, data)
			}
		})
	}
}

// project-owned DTOs must not carry json tags; dd owns all payload binding.
func TestNoJSONTagsOnProjectDTOs(t *testing.T) {
	types := []any{
		report.Coverage{}, report.FileCounts{}, report.QualityRef{}, report.Exclusion{},
		report.DeadPattern{}, report.MapFile{}, report.MapGroup{}, report.AuditResponse{},
		broker.CollectReviewResponse{}, broker.ReviewSummary{}, broker.ExcludedQuality{},
		broker.TriageFindingOutput{}, broker.StartReviewResponse{}, broker.ListReviewsResponse{}, broker.AuditCoverageRequest{},
		monitor.ReviewStatus{}, monitor.ReviewerInfo{}, monitor.QualityInfo{},
		errs.Info{}, StartReviewInput{}, StartReviewOutput{}, CollectReviewInput{}, AuditCoverageInput{},
		CollectReviewOutput{}, ToolErrorOutput{}, ErrorOutput{},
	}
	for _, v := range types {
		checkNoJSONTags(t, reflect.ValueOf(v), reflect.TypeOf(v).Name())
	}
}

func checkNoJSONTags(t *testing.T, v reflect.Value, path string) {
	t.Helper()
	if !v.IsValid() {
		return
	}
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return
	}
	tv := v.Type()
	for i := 0; i < tv.NumField(); i++ {
		f := tv.Field(i)
		if tag := f.Tag.Get("json"); tag != "" && tag != "-" {
			t.Errorf("%s.%s carries json tag %q; project DTOs must bind through dd only", path, f.Name, tag)
		}
		if f.Type.Kind() == reflect.Struct || f.Type.Kind() == reflect.Pointer {
			checkNoJSONTags(t, v.Field(i), path+"."+f.Name)
		}
	}
}

// git + canon fixtures, mirroring the broker test helpers.

func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init")
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "Test User")
	return dir
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fixtureCanon(t *testing.T, project string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go-conventions", "df-logging.md"), `---
id: df-logging
territory:
  - "**/*.go"
---
# df logging
`)
	writeFile(t, filepath.Join(root, "projects", project, "rubric.yaml"), fmt.Sprintf(`project:
  repo: %q
qualities:
  - ref: go-conventions/df-logging
    blocking: true
`, project))
	return root
}
