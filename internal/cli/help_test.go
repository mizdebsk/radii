package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mizdebsk/radii/internal/api"
	"github.com/mizdebsk/radii/internal/mocks"
)

func TestHelpCommand(t *testing.T) {
	run := func(args ...string) (string, error) {
		t.Helper()
		output, err := os.CreateTemp(t.TempDir(), "stdout")
		if err != nil {
			t.Fatal(err)
		}
		defer output.Close()
		stdout := os.Stdout
		os.Stdout = output
		defer func() { os.Stdout = stdout }()

		err = Run(append([]string{"radii"}, args...), "test", func() (api.CoreDeps, error) {
			t.Fatal("help must not initialize system dependencies")
			return api.CoreDeps{}, nil
		})
		data, readErr := os.ReadFile(output.Name())
		if readErr != nil {
			t.Fatal(readErr)
		}
		return string(data), err
	}

	root, err := run("--help")
	if err != nil || root == "" {
		t.Fatalf("--help: %q, %v", root, err)
	}
	if got, err := run(); err == nil || got != root {
		t.Errorf("no command: got %q, %v; want root help and an error", got, err)
	}
	if got, err := run("help"); err != nil || got != root {
		t.Errorf("help: got %q, %v; want root help", got, err)
	}
	if got, err := run("--skip-subscriptions", "help"); err != nil || got != root {
		t.Errorf("help after global option: got %q, %v; want root help", got, err)
	}

	for _, name := range []string{"install", "in", "remove", "rm", "list", "ls", "config"} {
		t.Run(name, func(t *testing.T) {
			want, err := run(name, "--help")
			if err != nil || want == "" || want == root {
				t.Fatalf("%s --help: %q, %v", name, want, err)
			}
			if got, err := run("help", name); err != nil || got != want {
				t.Errorf("help %s: got %q, %v; want %q", name, got, err, want)
			}
		})
	}
	for _, args := range [][]string{{"help", "unknown"}, {"help", "remove", "--all"}} {
		if _, err := run(args...); err == nil {
			t.Errorf("%v: expected an error", args)
		}
	}
}

func TestInstallHelpAfterKernelOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--kernel-variant", "64k", "--help"},
		{"--kernel", "6.12.0-211.51.1.el10_2", "--help"},
		{"--kernel", "6.12.0-211.51.1.el10_2", "--kernel-variant", "64k", "--help"},
		{"--kernel-variant", "", "--help"},
		{"--kernel-variant", "64k", "-h"},
		{"--kernel-variant=64k", "--help"},
		{"-K", "6.12.0-211.51.1.el10_2", "--help"},
		{"--help"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			output, err := os.CreateTemp(t.TempDir(), "stdout")
			if err != nil {
				t.Fatal(err)
			}
			defer output.Close()
			stdout := os.Stdout
			os.Stdout = output
			defer func() { os.Stdout = stdout }()

			ctrl := gomock.NewController(t)
			deps := api.CoreDeps{
				Providers:         []api.Provider{mocks.NewMockProvider(ctrl)},
				PackageManager:    mocks.NewMockPackageManager(ctrl),
				RepositoryManager: mocks.NewMockRepositoryManager(ctrl),
			}
			if err := Execute(append([]string{"radii", "install"}, args...), deps, "test"); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(output.Name())
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"Usage:", "radii install", "-K, --kernel RELEASE", "--kernel-variant VARIANT"} {
				if !strings.Contains(string(data), want) {
					t.Errorf("help output missing %q: %s", want, data)
				}
			}
		})
	}
}
