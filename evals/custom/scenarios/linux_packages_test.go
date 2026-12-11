package scenarios

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/open-telemetry/opentelemetry-packaging/testutil/otelsink"

	"github.com/dash0hq/agent-skills/evals/custom/internal/testutil"
)

func linuxPackagesSpecOrFail(t *testing.T, id string) linuxPackagesSpec {
	t.Helper()
	spec, ok := linuxPackagesSpecFor(id)
	require.True(t, ok, "spec of %s", id)
	return spec
}

func TestLinuxPackagesScenarios(t *testing.T) {
	root := testutil.RepoRoot(t)
	for _, spec := range linuxPackagesSpecs {
		t.Run(spec.id, func(t *testing.T) {
			sc := spec.scenario()
			require.Contains(t, sc.RuleFiles, "skills/otel-instrumentation/rules/platforms/linux-packages.md")
			for _, rel := range spec.fixture.appFiles {
				_, err := os.Stat(filepath.Join(root, filepath.FromSlash(spec.fixture.dir), filepath.FromSlash(rel)))
				require.NoError(t, err, "application file %s of %s", rel, spec.fixture.dir)
			}
			require.Contains(t, sc.Prompt, `"`+spec.fixture.serviceName+`"`)
			switch spec.path {
			case linuxPackagesDash0:
				require.Contains(t, sc.RuleFiles, "skills/otel-instrumentation/rules/platforms/linux-packages-dash0.md")
				require.Contains(t, sc.Prompt, "Dash0 is the only telemetry backend.")
			case linuxPackagesUpstream:
				require.Contains(t, sc.RuleFiles, "skills/otel-instrumentation/rules/platforms/linux-packages-opentelemetry.md")
				require.Contains(t, sc.Prompt, "do not use the Dash0 packages")
			}
		})
	}
}

func TestLinuxPackagesPromptNamesTheHost(t *testing.T) {
	deb := linuxPackagesSpecOrFail(t, LinuxPackagesJavaDash0ID).scenario().Prompt
	require.Contains(t, deb, "stands in for the host, a Debian or Ubuntu machine on which")
	rpm := linuxPackagesSpecOrFail(t, LinuxPackagesRPMJavaDash0ID).scenario().Prompt
	require.Contains(t, rpm, "stands in for the host, a Red Hat Enterprise Linux 9 machine on which")
}

// TestLinuxPackagesUBIFixturesMatchTheirApplications keeps the application
// files of every UBI fixture identical to the fixture it is the twin of, so
// the DEB and RPM scenarios of a runtime instrument the same application.
func TestLinuxPackagesUBIFixturesMatchTheirApplications(t *testing.T) {
	root := testutil.RepoRoot(t)
	twins := map[string]linuxPackagesFixture{}
	for _, spec := range linuxPackagesSpecs {
		if spec.fixture.host == linuxPackagesDebian {
			twins[spec.fixture.language] = spec.fixture
		}
	}
	for _, spec := range linuxPackagesSpecs {
		if spec.fixture.host != linuxPackagesRHEL {
			continue
		}
		deb, ok := twins[spec.fixture.language]
		require.True(t, ok, "%s has no DEB twin", spec.id)
		require.Equal(t, deb.appFiles, spec.fixture.appFiles, spec.id)
		require.Equal(t, deb.serviceName, spec.fixture.serviceName, spec.id)
		for _, rel := range spec.fixture.appFiles {
			want, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(deb.dir), filepath.FromSlash(rel)))
			require.NoError(t, err)
			got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(spec.fixture.dir), filepath.FromSlash(rel)))
			require.NoError(t, err)
			require.Equal(t, string(want), string(got), "%s differs between %s and %s", rel, deb.dir, spec.fixture.dir)
		}
	}
}

func TestLinuxPackagesPromptListsEditableFiles(t *testing.T) {
	ruby := linuxPackagesSpecOrFail(t, LinuxPackagesRubyDash0ID).scenario().Prompt
	require.Contains(t, ruby, "dependency manifests (Gemfile)")
	require.Contains(t, ruby, "You may change config.ru")

	python := linuxPackagesSpecOrFail(t, LinuxPackagesPythonOpenTelemetryID).scenario().Prompt
	require.Contains(t, python, "dependency manifests (app.py, requirements.txt)")
	require.NotContains(t, python, "You may change")
}

func TestCheckAppFilesUnchanged(t *testing.T) {
	spec := linuxPackagesSpecOrFail(t, LinuxPackagesRubyDash0ID)
	original := filepath.Join(testutil.RepoRoot(t), filepath.FromSlash(spec.fixture.dir))
	copyApp := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		for _, rel := range spec.fixture.appFiles {
			data, err := os.ReadFile(filepath.Join(original, rel))
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(dir, rel), data, 0o644))
		}
		return dir
	}

	t.Run("passes on the untouched fixture", func(t *testing.T) {
		require.NoError(t, checkAppFilesUnchanged(spec, original, copyApp(t)))
	})

	t.Run("passes when path B edits config.ru", func(t *testing.T) {
		dir := copyApp(t)
		require.NoError(t, os.WriteFile(filepath.Join(dir, "config.ru"), []byte("run CheckoutApp.new\n"), 0o644))
		require.NoError(t, checkAppFilesUnchanged(spec, original, dir))
	})

	t.Run("fails when the Gemfile gains a dependency", func(t *testing.T) {
		dir := copyApp(t)
		f, err := os.OpenFile(filepath.Join(dir, "Gemfile"), os.O_APPEND|os.O_WRONLY, 0)
		require.NoError(t, err)
		_, err = f.WriteString("gem 'opentelemetry-sdk'\n")
		require.NoError(t, err)
		require.NoError(t, f.Close())
		require.ErrorContains(t, checkAppFilesUnchanged(spec, original, dir), "Gemfile")
	})

	t.Run("fails when a frozen file disappears", func(t *testing.T) {
		dir := copyApp(t)
		require.NoError(t, os.Remove(filepath.Join(dir, "Gemfile")))
		require.ErrorContains(t, checkAppFilesUnchanged(spec, original, dir), "Gemfile")
	})
}

func TestCheckLinuxPackagesProbe(t *testing.T) {
	const preload = "/usr/lib/opentelemetry/injector/libotelinject.so\n--- packages\n"
	dash0 := linuxPackagesSpecOrFail(t, LinuxPackagesPythonDash0ID)
	upstream := linuxPackagesSpecOrFail(t, LinuxPackagesPythonOpenTelemetryID)

	t.Run("passes with the injector and the path's language package", func(t *testing.T) {
		out := preload + "dash0-injector installed\ndash0-keyring installed\ndash0-python-autoinstrumentation installed\n"
		require.NoError(t, checkLinuxPackagesProbe(dash0, out))
		out = preload + "opentelemetry-injector installed\nopentelemetry-python-autoinstrumentation installed\n"
		require.NoError(t, checkLinuxPackagesProbe(upstream, out))
	})

	t.Run("passes with packages from the rpm database", func(t *testing.T) {
		rpm := linuxPackagesSpecOrFail(t, LinuxPackagesRPMPythonDash0ID)
		out := preload + "dash0-keyring installed\ndash0-injector installed\ndash0-python-autoinstrumentation installed\n"
		require.NoError(t, checkLinuxPackagesProbe(rpm, out))
	})

	t.Run("fails without the injector in the preload list", func(t *testing.T) {
		out := "--- packages\ndash0-python-autoinstrumentation installed\n"
		require.ErrorContains(t, checkLinuxPackagesProbe(dash0, out), "does not load the injector")
	})

	t.Run("fails when the language package is missing or only configured", func(t *testing.T) {
		out := preload + "dash0-injector installed\ndash0-python-autoinstrumentation config-files\n"
		require.ErrorContains(t, checkLinuxPackagesProbe(dash0, out), "does not have dash0-python-autoinstrumentation installed")
	})

	t.Run("fails when the other path's language package is installed", func(t *testing.T) {
		out := preload + "opentelemetry-injector installed\nopentelemetry-python-autoinstrumentation installed\ndash0-java-autoinstrumentation installed\n"
		err := checkLinuxPackagesProbe(upstream, out)
		require.ErrorContains(t, err, "dash0-java-autoinstrumentation installed, from the package set this scenario excludes")
	})
}

func TestAssertLinuxPackagesPath(t *testing.T) {
	const service = "python-host-eval"
	dash0Resource := map[string]string{
		"service.name":          service,
		"dash0.package.name":    "dash0-python-autoinstrumentation",
		"telemetry.distro.name": "dash0-python",
	}
	upstreamResource := map[string]string{"service.name": service, "telemetry.sdk.language": "python"}
	span := serverSpan(nil)

	t.Run("path B passes on the Dash0 package marker", func(t *testing.T) {
		sink := otelsink.Start(t)
		feedSpans(t, sink, dash0Resource, span)
		require.NoError(t, assertLinuxPackagesPath(service, linuxPackagesDash0, "dash0-python-autoinstrumentation")(t, sink))
	})

	t.Run("path B fails without the marker", func(t *testing.T) {
		sink := otelsink.Start(t)
		feedSpans(t, sink, upstreamResource, span)
		err := assertLinuxPackagesPath(service, linuxPackagesDash0, "dash0-python-autoinstrumentation")(t, sink)
		require.ErrorContains(t, err, "did not come from the Dash0 package")
	})

	t.Run("path A passes without a Dash0 marker", func(t *testing.T) {
		sink := otelsink.Start(t)
		feedSpans(t, sink, upstreamResource, span)
		require.NoError(t, assertLinuxPackagesPath(service, linuxPackagesUpstream, "opentelemetry-python-autoinstrumentation")(t, sink))
	})

	t.Run("path A fails on the Dash0 marker", func(t *testing.T) {
		sink := otelsink.Start(t)
		feedSpans(t, sink, dash0Resource, span)
		err := assertLinuxPackagesPath(service, linuxPackagesUpstream, "opentelemetry-python-autoinstrumentation")(t, sink)
		require.True(t, strings.Contains(err.Error(), "did not come from the upstream package"), err.Error())
	})
}
