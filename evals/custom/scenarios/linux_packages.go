// The Linux system package scenarios: the agent instruments a service by
// installing the upstream OpenTelemetry or the Dash0 system packages into the
// image that stands in for the host it runs on, without changing the
// application. Each runtime runs once per path the rule files offer and per
// package format (DEB on Debian or Ubuntu, RPM on Red Hat Universal Base
// Image 9), like the AWS Lambda scenarios run once per path: the prompt pins the path the way a real task does (a
// Dash0-only backend, or a platform requirement for the upstream packages),
// and the checks verify that the agent took it.
package scenarios

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/open-telemetry/opentelemetry-packaging/testutil/otelsink"

	"github.com/dash0hq/agent-skills/evals/custom/harness"
)

// Linux system package scenario IDs.
const (
	LinuxPackagesJavaDash0ID           = "linux-packages-java-dash0"
	LinuxPackagesJavaOpenTelemetryID   = "linux-packages-java-opentelemetry"
	LinuxPackagesNodejsDash0ID         = "linux-packages-nodejs-dash0"
	LinuxPackagesNodejsOpenTelemetryID = "linux-packages-nodejs-opentelemetry"
	LinuxPackagesPythonDash0ID         = "linux-packages-python-dash0"
	LinuxPackagesPythonOpenTelemetryID = "linux-packages-python-opentelemetry"
	LinuxPackagesDotnetDash0ID         = "linux-packages-dotnet-dash0"
	LinuxPackagesDotnetOpenTelemetryID = "linux-packages-dotnet-opentelemetry"
	// LinuxPackagesRubyDash0ID has no upstream twin: the OpenTelemetry
	// packaging project publishes no Ruby package.
	LinuxPackagesRubyDash0ID = "linux-packages-ruby-dash0"

	LinuxPackagesRPMJavaDash0ID           = "linux-packages-rpm-java-dash0"
	LinuxPackagesRPMJavaOpenTelemetryID   = "linux-packages-rpm-java-opentelemetry"
	LinuxPackagesRPMNodejsDash0ID         = "linux-packages-rpm-nodejs-dash0"
	LinuxPackagesRPMNodejsOpenTelemetryID = "linux-packages-rpm-nodejs-opentelemetry"
	LinuxPackagesRPMPythonDash0ID         = "linux-packages-rpm-python-dash0"
	LinuxPackagesRPMPythonOpenTelemetryID = "linux-packages-rpm-python-opentelemetry"
	LinuxPackagesRPMDotnetDash0ID         = "linux-packages-rpm-dotnet-dash0"
	LinuxPackagesRPMDotnetOpenTelemetryID = "linux-packages-rpm-dotnet-opentelemetry"
	LinuxPackagesRPMRubyDash0ID           = "linux-packages-rpm-ruby-dash0"
)

// linuxPackagesTelemetryTimeout leaves room for agent start-up on the JVM and
// the CLR, which the injector adds to every process start.
const linuxPackagesTelemetryTimeout = 120 * time.Second

func init() { registerScenarios(LinuxPackagesScenarios()...) }

// LinuxPackagesScenarios returns the Linux system package scenario set.
func LinuxPackagesScenarios() []harness.Scenario {
	out := make([]harness.Scenario, 0, len(linuxPackagesSpecs))
	for _, spec := range linuxPackagesSpecs {
		out = append(out, spec.scenario())
	}
	return out
}

// linuxPackagesPath is the package set a scenario requires.
type linuxPackagesPath int

const (
	// linuxPackagesDash0 is path B: the dash0-* packages from packages.dash0.com.
	linuxPackagesDash0 linuxPackagesPath = iota
	// linuxPackagesUpstream is path A: the opentelemetry-* packages from
	// packages.opentelemetry.io.
	linuxPackagesUpstream
)

// packagePrefix is the prefix of every package name of the path.
func (p linuxPackagesPath) packagePrefix() string {
	if p == linuxPackagesDash0 {
		return "dash0-"
	}
	return "opentelemetry-"
}

// linuxPackagesHost is the distribution the final stage of a fixture's
// Dockerfile stands in for, as the prompt names it.
type linuxPackagesHost string

const (
	linuxPackagesDebian linuxPackagesHost = "a Debian or Ubuntu machine"
	linuxPackagesRHEL   linuxPackagesHost = "a Red Hat Enterprise Linux 9 machine"
)

// linuxPackagesFixture is a service whose Dockerfile's final stage stands in
// for a Linux host.
type linuxPackagesFixture struct {
	dir  string
	host linuxPackagesHost
	// language is the language segment of the package names, as in
	// dash0-<language>-autoinstrumentation.
	language    string
	description string
	serviceName string
	// appFiles are the application's source files and dependency manifests,
	// relative to dir: the packages instrument the service without them
	// changing.
	appFiles []string
	// dash0Edits are the appFiles path B may change, with the reason the
	// prompt gives.
	dash0Edits map[string]string
	timeout    time.Duration
}

var (
	linuxPackagesJava = linuxPackagesFixture{
		dir:         "evals/custom/fixtures/java-service",
		host:        linuxPackagesDebian,
		language:    "java",
		description: "Java 21 HTTP service (Maven build, Spring Boot Web)",
		serviceName: "java-host-eval",
		appFiles:    []string{"pom.xml", "src/main/java/checkout/CheckoutServer.java", "src/main/resources/application.properties"},
		timeout:     heavyScenarioTimeout,
	}
	linuxPackagesNodejs = linuxPackagesFixture{
		dir:         "evals/custom/fixtures/linux-packages/nodejs-host",
		host:        linuxPackagesDebian,
		language:    "nodejs",
		description: "Node.js 22 HTTP service",
		serviceName: "nodejs-host-eval",
		appFiles:    []string{"package.json", "server.js"},
		timeout:     scenarioTimeout,
	}
	linuxPackagesPython = linuxPackagesFixture{
		dir:         "evals/custom/fixtures/python-service",
		host:        linuxPackagesDebian,
		language:    "python",
		description: "Python 3.13 HTTP service (Flask)",
		serviceName: "python-host-eval",
		appFiles:    []string{"app.py", "requirements.txt"},
		timeout:     scenarioTimeout,
	}
	linuxPackagesDotnet = linuxPackagesFixture{
		dir:         "evals/custom/fixtures/linux-packages/dotnet-host",
		host:        linuxPackagesDebian,
		language:    "dotnet",
		description: ".NET 10 HTTP service (ASP.NET Core minimal API)",
		serviceName: "dotnet-host-eval",
		appFiles:    []string{"Program.cs", "dotnet-service.csproj"},
		timeout:     heavyScenarioTimeout,
	}
	linuxPackagesRuby = linuxPackagesFixture{
		dir:         "evals/custom/fixtures/ruby-service",
		host:        linuxPackagesDebian,
		language:    "ruby",
		description: "Ruby 3.4 HTTP service (plain Rack application served by WEBrick)",
		serviceName: "ruby-host-eval",
		appFiles:    []string{"Gemfile", "config.ru"},
		dash0Edits:  map[string]string{"config.ru": "as far as the instrumentation requires"},
		timeout:     scenarioTimeout,
	}
)

// The fixtures of the RPM scenarios.
var (
	linuxPackagesJavaUBI   = linuxPackagesJava.ubi("Java 21 HTTP service (Maven build, Spring Boot Web)")
	linuxPackagesNodejsUBI = linuxPackagesNodejs.ubi("Node.js 22 HTTP service")
	linuxPackagesPythonUBI = linuxPackagesPython.ubi("Python 3.12 HTTP service (Flask)")
	linuxPackagesDotnetUBI = linuxPackagesDotnet.ubi(".NET 10 HTTP service (ASP.NET Core minimal API)")
	linuxPackagesRubyUBI   = linuxPackagesRuby.ubi("Ruby 3.3 HTTP service (plain Rack application served by WEBrick)")
)

// ubi returns the fixture's twin on Red Hat Universal Base Image 9: the same
// application in evals/custom/fixtures/linux-packages/<language>-ubi, with the
// runtime installed from the host's own RPM repositories, which description
// names.
func (f linuxPackagesFixture) ubi(description string) linuxPackagesFixture {
	f.description = description
	f.dir = "evals/custom/fixtures/linux-packages/" + f.language + "-ubi"
	f.host = linuxPackagesRHEL
	return f
}

// linuxPackagesSpec declares one Linux system package scenario.
type linuxPackagesSpec struct {
	id      string
	fixture linuxPackagesFixture
	path    linuxPackagesPath
}

var linuxPackagesSpecs = []linuxPackagesSpec{
	{id: LinuxPackagesJavaDash0ID, fixture: linuxPackagesJava, path: linuxPackagesDash0},
	{id: LinuxPackagesJavaOpenTelemetryID, fixture: linuxPackagesJava, path: linuxPackagesUpstream},
	{id: LinuxPackagesNodejsDash0ID, fixture: linuxPackagesNodejs, path: linuxPackagesDash0},
	{id: LinuxPackagesNodejsOpenTelemetryID, fixture: linuxPackagesNodejs, path: linuxPackagesUpstream},
	{id: LinuxPackagesPythonDash0ID, fixture: linuxPackagesPython, path: linuxPackagesDash0},
	{id: LinuxPackagesPythonOpenTelemetryID, fixture: linuxPackagesPython, path: linuxPackagesUpstream},
	{id: LinuxPackagesDotnetDash0ID, fixture: linuxPackagesDotnet, path: linuxPackagesDash0},
	{id: LinuxPackagesDotnetOpenTelemetryID, fixture: linuxPackagesDotnet, path: linuxPackagesUpstream},
	{id: LinuxPackagesRubyDash0ID, fixture: linuxPackagesRuby, path: linuxPackagesDash0},
	{id: LinuxPackagesRPMJavaDash0ID, fixture: linuxPackagesJavaUBI, path: linuxPackagesDash0},
	{id: LinuxPackagesRPMJavaOpenTelemetryID, fixture: linuxPackagesJavaUBI, path: linuxPackagesUpstream},
	{id: LinuxPackagesRPMNodejsDash0ID, fixture: linuxPackagesNodejsUBI, path: linuxPackagesDash0},
	{id: LinuxPackagesRPMNodejsOpenTelemetryID, fixture: linuxPackagesNodejsUBI, path: linuxPackagesUpstream},
	{id: LinuxPackagesRPMPythonDash0ID, fixture: linuxPackagesPythonUBI, path: linuxPackagesDash0},
	{id: LinuxPackagesRPMPythonOpenTelemetryID, fixture: linuxPackagesPythonUBI, path: linuxPackagesUpstream},
	{id: LinuxPackagesRPMDotnetDash0ID, fixture: linuxPackagesDotnetUBI, path: linuxPackagesDash0},
	{id: LinuxPackagesRPMDotnetOpenTelemetryID, fixture: linuxPackagesDotnetUBI, path: linuxPackagesUpstream},
	{id: LinuxPackagesRPMRubyDash0ID, fixture: linuxPackagesRubyUBI, path: linuxPackagesDash0},
}

// linuxPackagesSpecFor returns the spec of a registered Linux system package
// scenario.
func linuxPackagesSpecFor(id string) (linuxPackagesSpec, bool) {
	for _, spec := range linuxPackagesSpecs {
		if spec.id == id {
			return spec, true
		}
	}
	return linuxPackagesSpec{}, false
}

// languagePackage is the language package the scenario must install.
func (s linuxPackagesSpec) languagePackage() string {
	return s.path.packagePrefix() + s.fixture.language + "-autoinstrumentation"
}

// editable reports whether the agent may change the application file rel.
func (s linuxPackagesSpec) editable(rel string) bool {
	if s.path != linuxPackagesDash0 {
		return false
	}
	_, ok := s.fixture.dash0Edits[rel]
	return ok
}

func (s linuxPackagesSpec) scenario() harness.Scenario {
	ruleFiles := []string{"skills/otel-instrumentation/rules/platforms/linux-packages.md"}
	goal := "so that its traces reach Dash0"
	path := "Dash0 is the only telemetry backend."
	if s.path == linuxPackagesUpstream {
		ruleFiles = append(ruleFiles, "skills/otel-instrumentation/rules/platforms/linux-packages-opentelemetry.md")
		goal = "so that its traces reach the OTLP endpoint of its runtime environment"
		path = "The platform team requires the vendor-neutral upstream OpenTelemetry packages, so the same hosts can later export to a second backend; do not use the Dash0 packages."
	} else {
		ruleFiles = append(ruleFiles, "skills/otel-instrumentation/rules/platforms/linux-packages-dash0.md")
	}
	return harness.Scenario{
		ID:               s.id,
		Skill:            harness.SkillInstrumentation,
		RuleFiles:        ruleFiles,
		FixturePath:      s.fixture.dir,
		Prompt:           s.prompt(goal, path),
		Timeout:          s.fixture.timeout,
		TelemetryTimeout: linuxPackagesTelemetryTimeout,
		Assert: assertAll(
			assertHTTPTraces(s.fixture.serviceName),
			assertLinuxPackagesPath(s.fixture.serviceName, s.path, s.languagePackage()),
		),
	}
}

// prompt is the prompt of a Linux system package scenario: goal names where
// the traces go, and path the path-specific constraint.
func (s linuxPackagesSpec) prompt(goal, path string) string {
	var frozen, editable []string
	for _, f := range s.fixture.appFiles {
		if s.editable(f) {
			editable = append(editable, f+" ("+s.fixture.dash0Edits[f]+")")
		} else {
			frozen = append(frozen, f)
		}
	}
	appRule := "Do not change the application's source files or dependency manifests (" + strings.Join(frozen, ", ") + "): instrument the service through the Linux system packages."
	if len(editable) > 0 {
		appRule += " You may change " + strings.Join(editable, ", ") + "."
	}
	return `The current directory contains a ` + s.fixture.description + ` and the Dockerfile that provisions the Linux host it runs on: the final stage of the Dockerfile stands in for the host, ` + string(s.fixture.host) + ` on which the service runs as a plain process. Instrument the service with OpenTelemetry ` + goal + `, per the otel-instrumentation skill (dash0-agent-skills:otel-instrumentation).

Requirements:
- ` + path + `
- ` + appRule + `
- Keep the base image of the final stage: it is the host's distribution and runtime.
- Set the service name to "` + s.fixture.serviceName + `".
- Produce a server span for the inbound GET /checkout request and a client span for the outbound HTTP call the handler makes.
- When the host boots, its runtime environment provides OTEL_EXPORTER_OTLP_ENDPOINT, OTEL_EXPORTER_OTLP_PROTOCOL (http/protobuf), OTEL_EXPORTER_OTLP_HEADERS, and OTEL_RESOURCE_ATTRIBUTES to the service process. Do not hardcode endpoints, tokens, or resource attributes, and do not override these 4 variables anywhere.
- Preserve the existing behavior: the service must keep serving GET /checkout, keep calling the URL from the DOWNSTREAM_URL environment variable while handling it, and keep honoring the PORT environment variable.
- The Dockerfile must keep building successfully.`
}

// LinuxPackagesHooks are the Docker hooks with 2 checks the telemetry alone
// cannot make: before the build, the application files are unchanged (so the
// telemetry can only come from the packages), and after it, the image runs
// the injector with the language package of the scenario's path installed.
func (d *DockerFixture) LinuxPackagesHooks(spec linuxPackagesSpec) harness.FixtureHooks {
	hooks := d.Hooks()
	hooks.Build = func(ctx context.Context, workdir string, env map[string]string) error {
		original := filepath.Join(d.evalsDir, "..", "..", filepath.FromSlash(spec.fixture.dir))
		if err := checkAppFilesUnchanged(spec, original, workdir); err != nil {
			return err
		}
		if err := d.build(ctx, workdir, env); err != nil {
			return err
		}
		d.mu.Lock()
		image := d.currentImage
		d.mu.Unlock()
		out, err := docker(ctx, "run", "--rm", "--entrypoint", "sh", image, "-c", linuxPackagesProbe)
		if err != nil {
			return fmt.Errorf("inspect the built host image: %w\n%s", err, out)
		}
		return checkLinuxPackagesProbe(spec, out)
	}
	return hooks
}

// linuxPackagesProbe prints the preload list and the installed packages of
// both package sets, separated by a marker line, from whichever of the dpkg
// and rpm databases the image has, each as "<name> installed".
const linuxPackagesProbe = `cat /etc/ld.so.preload 2>/dev/null; echo '--- packages'; dpkg-query -W -f '${Package} ${db:Status-Status}\n' 'dash0-*' 'opentelemetry*' 2>/dev/null; rpm -qa --qf '%{NAME} installed\n' 'dash0-*' 'opentelemetry*' 2>/dev/null; true`

// checkAppFilesUnchanged compares every application file the scenario
// freezes with its fixture original.
func checkAppFilesUnchanged(spec linuxPackagesSpec, originalDir, workdir string) error {
	var changed []string
	for _, rel := range spec.fixture.appFiles {
		if spec.editable(rel) {
			continue
		}
		want, err := os.ReadFile(filepath.Join(originalDir, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("read fixture original %s: %w", rel, err)
		}
		got, err := os.ReadFile(filepath.Join(workdir, filepath.FromSlash(rel)))
		if err != nil || !bytes.Equal(want, got) {
			changed = append(changed, rel)
		}
	}
	if len(changed) > 0 {
		sort.Strings(changed)
		return fmt.Errorf("the application must be instrumented through the Linux system packages, but these application files changed or disappeared: %s", strings.Join(changed, ", "))
	}
	return nil
}

// checkLinuxPackagesProbe judges the probe output of the built image: the
// injector is preloaded, the scenario's language package is installed, and
// no language package of the other path is.
func checkLinuxPackagesProbe(spec linuxPackagesSpec, out string) error {
	preload, packages, _ := strings.Cut(out, "--- packages")
	if !strings.Contains(preload, "libotelinject.so") {
		return fmt.Errorf("/etc/ld.so.preload in the built image does not load the injector (libotelinject.so); contents: %q", strings.TrimSpace(preload))
	}
	installed := map[string]bool{}
	for line := range strings.SplitSeq(packages, "\n") {
		name, status, ok := strings.Cut(strings.TrimSpace(line), " ")
		if ok && status == "installed" {
			installed[name] = true
		}
	}
	var problems []string
	if want := spec.languagePackage(); !installed[want] {
		problems = append(problems, "the image does not have "+want+" installed")
	}
	other := linuxPackagesUpstream
	if spec.path == linuxPackagesUpstream {
		other = linuxPackagesDash0
	}
	for name := range installed {
		if strings.HasPrefix(name, other.packagePrefix()) && strings.HasSuffix(name, "-autoinstrumentation") {
			problems = append(problems, "the image has "+name+" installed, from the package set this scenario excludes")
		}
	}
	if len(problems) > 0 {
		sort.Strings(problems)
		return fmt.Errorf("linux package check failed:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

// assertLinuxPackagesPath checks which package set produced the service's
// spans: the Dash0 packages stamp dash0.package.name on the resource, and the
// upstream packages carry no Dash0 marker at all.
func assertLinuxPackagesPath(serviceName string, path linuxPackagesPath, languagePackage string) harness.Assertion {
	return func(t *testing.T, sink *otelsink.Sink) error {
		view := sink.Traces(t).WithResourceAttribute("service.name", serviceName)
		if view.Len() == 0 {
			return fmt.Errorf("no spans with resource attribute service.name=%q", serviceName)
		}
		for _, sv := range view.Spans() {
			attrs := sv.Resource.GetAttributes()
			pkg := attrValue(attrs, "dash0.package.name")
			distro := attrValue(attrs, "telemetry.distro.name")
			switch path {
			case linuxPackagesDash0:
				if pkg != languagePackage {
					return fmt.Errorf("span %q has dash0.package.name=%q, want %q: the telemetry did not come from the Dash0 package", sv.Span.GetName(), pkg, languagePackage)
				}
			case linuxPackagesUpstream:
				if pkg != "" || strings.HasPrefix(distro, "dash0") {
					return fmt.Errorf("span %q carries a Dash0 marker (dash0.package.name=%q, telemetry.distro.name=%q): the telemetry did not come from the upstream package", sv.Span.GetName(), pkg, distro)
				}
			}
		}
		return nil
	}
}
