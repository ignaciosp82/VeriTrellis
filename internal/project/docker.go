package project

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"
)

var dockerImageID = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// A busy engine can take several seconds to answer, for example on a CI runner
// that is still starting it.
var dockerProbeTimeout = 20 * time.Second

type DockerPlan struct {
	Executable string   `json:"executable"`
	BinaryHash string   `json:"binary_hash"`
	Host       string   `json:"host"`
	Engine     string   `json:"engine"`
	Image      string   `json:"image"`
	Bootstrap  string   `json:"bootstrap"`
	Flags      []string `json:"flags"`
}

func resolveDocker(ctx context.Context, image string) (*DockerPlan, error) {
	if !dockerImageID.MatchString(image) {
		return nil, errors.New("BLOCKED: Docker requires a pinned local image ID (sha256 followed by 64 lowercase hex characters)")
	}
	command, binaryHash, err := resolveCommand([]string{"docker"}, false)
	if err != nil {
		return nil, errors.New("BLOCKED: Docker CLI is unavailable")
	}
	hosts := []string{"unix:///var/run/docker.sock"}
	if runtime.GOOS == "windows" {
		hosts = []string{"npipe:////./pipe/dockerDesktopLinuxEngine", "npipe:////./pipe/docker_engine"}
	}
	plan := &DockerPlan{Executable: command[0], BinaryHash: binaryHash, Image: image, Bootstrap: dockerBootstrap}
	var slow error
	for _, host := range hosts {
		plan.Host = host
		data, err := plan.probe(ctx, "info", "--format", "{{json .}}")
		if errors.Is(err, errDockerSlow) {
			slow = err
		}
		var info struct {
			OSType, ID, ServerVersion           string
			MemoryLimit, CPUCfsQuota, PidsLimit bool
		}
		if err == nil && json.Unmarshal(data, &info) == nil && info.OSType == "linux" && info.ID != "" &&
			info.MemoryLimit && info.CPUCfsQuota && info.PidsLimit {
			plan.Engine = info.ID + " " + info.ServerVersion
			break
		}
	}
	if plan.Engine == "" && slow != nil {
		return nil, slow
	}
	if plan.Engine == "" {
		return nil, errors.New("BLOCKED: no local Linux Docker engine with memory, CPU and PID limits is available")
	}
	data, err := plan.probe(ctx, "image", "inspect", "--format", "{{json .}}", image)
	if errors.Is(err, errDockerSlow) {
		return nil, err
	}
	var info struct {
		ID, OS string
		Config struct{ Volumes map[string]any }
	}
	if err != nil || json.Unmarshal(data, &info) != nil || info.ID != image || info.OS != "linux" {
		return nil, errors.New("BLOCKED: pinned Linux image is unavailable in the local Docker engine")
	}
	if len(info.Config.Volumes) != 0 {
		return nil, errors.New("BLOCKED: the Docker image declares volumes")
	}
	plan.Flags = []string{
		"--rm", "--interactive", "--pull=never", "--network=none", "--read-only",
		"--cap-drop=ALL", "--security-opt=no-new-privileges", "--user=65532:65532",
		"--pids-limit=64", "--memory=512m", "--memory-swap=512m", "--cpus=1",
		"--tmpfs=/work:rw,exec,nosuid,nodev,size=128m,mode=1777",
		"--tmpfs=/tmp:rw,exec,nosuid,nodev,size=64m,mode=1777",
		"--workdir=/work", "--no-healthcheck", "--log-driver=none",
		"--env=HOME=/tmp", "--env=GOCACHE=/tmp/go-cache", "--env=GOENV=off",
		"--env=GOTOOLCHAIN=local", "--env=CGO_ENABLED=0", "--env=GOPROXY=off",
		"--env=PYTHONDONTWRITEBYTECODE=1", "--env=VT_PYTEST_REPORT=-",
		"--entrypoint=/bin/sh",
	}
	return plan, nil
}

var errDockerSlow = errors.New("the local Docker engine did not answer")

// probe reads engine state. It tells an engine that is too slow to answer from
// one that is missing, since only the first is worth trying again.
func (plan *DockerPlan) probe(ctx context.Context, args ...string) ([]byte, error) {
	probe, cancel := context.WithTimeout(ctx, dockerProbeTimeout)
	defer cancel()
	data, err := plan.command(probe, args...).Output()
	if err != nil && ctx.Err() == nil && errors.Is(probe.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("BLOCKED: %w within %s; try again", errDockerSlow, dockerProbeTimeout)
	}
	return data, err
}

func (plan *DockerPlan) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, plan.Executable, append([]string{"--host", plan.Host}, args...)...)
	cmd.Env = verificationEnvironment()
	return cmd
}

const dockerBootstrap = `tar -xf - -C /work || exit 124; exec "$@"`

func (plan *DockerPlan) runArgs(name string, command []string) []string {
	args := append([]string{"run", "--name", name}, plan.Flags...)
	args = append(args, plan.Image, "-c", plan.Bootstrap, "vt-test")
	return append(args, command...)
}

func runDocker(ctx context.Context, plan VerificationPlan) (VerificationResult, error) {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(plan.TimeoutSeconds)*time.Second)
	defer cancel()
	start := time.Now()
	snapshot, err := os.CreateTemp("", "vt-docker-*.tar")
	if err != nil {
		return VerificationResult{}, err
	}
	defer os.Remove(snapshot.Name())
	defer snapshot.Close()
	archive := exec.CommandContext(runCtx, "git", "archive", "--format=tar", plan.Revision)
	archive.Dir = plan.Root
	archive.Env = gitReadEnvironment()
	archive.Stdout = &boundedArchive{writer: snapshot, remaining: 128 << 20}
	if err := archive.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return VerificationResult{Outcome: "TIMEOUT", Duration: time.Since(start)}, nil
		}
		return VerificationResult{}, fmt.Errorf("BLOCKED: could not export the Git revision within the snapshot limit: %w", err)
	}
	if _, err := snapshot.Seek(0, io.SeekStart); err != nil {
		return VerificationResult{}, err
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	name := fmt.Sprintf("vt-check-%x", nonce)
	cmd := plan.Docker.command(runCtx, plan.Docker.runArgs(name, dockerCommand(plan))...)
	cmd.Stdin = snapshot
	var output goTestOutput
	var diagnostics stderrTail
	kind, writesReports := reportKinds[plan.ResultFormat]
	switch {
	case writesReports:
		output.limit = kind.limit + 1<<20 // tar headers and padding
	case isScanner(plan.ResultFormat):
		output.limit = osvOutputLimit
		cmd.Stderr = &diagnostics
	default:
		output.limit = plan.goOutputLimit()
	}
	if plan.ResultFormat == "go-test-json" || plan.ResultFormat == "pytest" || writesReports || isScanner(plan.ResultFormat) {
		cmd.Stdout = &output
		cmd.WaitDelay = time.Second
	}
	err = cmd.Run()
	result := VerificationResult{Outcome: "ERROR", Duration: time.Since(start)}
	if runCtx.Err() != nil {
		if err := plan.Docker.removeContainer(name); err != nil {
			return result, err
		}
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			result.Outcome = "TIMEOUT"
			if isScanner(plan.ResultFormat) {
				result.Outcome, result.Scan = scanOutcome(plan, result, output, diagnostics)
			}
			if plan.ResultFormat == mutationFormat {
				result.Outcome, result.Mutation = mutationOutcome(nil, nil, plan, result.Outcome, nil)
			}
			return result, nil
		}
		return result, runCtx.Err()
	}
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
		if code == 125 {
			if err := plan.Docker.removeContainer(name); err != nil {
				return result, err
			}
			return result, errors.New("BLOCKED: Docker could not start the constrained container")
		}
	} else if err != nil {
		if cleanupErr := plan.Docker.removeContainer(name); cleanupErr != nil {
			return result, cleanupErr
		}
		return result, fmt.Errorf("BLOCKED: Docker command failed: %w", err)
	}
	result.ExitCode = &code
	switch {
	case code < 0 || code >= 124:
	case code == 0:
		result.Outcome = "PASSED"
	default:
		result.Outcome = "FAILED"
	}
	switch {
	case plan.ResultFormat == "go-test-json" && result.Outcome != "ERROR":
		result.readGoResults(plan, output)
	case plan.ResultFormat == "pytest" && !output.truncated && result.Outcome != "ERROR":
		result.Outcome = decodePytestOutcome(output.data.Bytes(), plan.Selector, code)
	case plan.ResultFormat == mutationFormat && result.Outcome == "ERROR":
		result.Outcome, result.Mutation = mutationOutcome(nil, nil, plan, result.Outcome, nil)
	case plan.ResultFormat == mutationFormat:
		reports, err := kind.readArchive(output.data.Bytes())
		if output.truncated {
			err = errors.New("the mutation report exceeds the size limit")
		}
		result.Outcome, result.Mutation = mutationOutcome(reports, err, plan, result.Outcome, &code)
	case plan.ResultFormat == "junit-xml" && result.Outcome != "ERROR":
		reports, err := kind.readArchive(output.data.Bytes())
		if output.truncated || err != nil {
			result.Outcome = "ERROR"
		} else {
			result.Outcome, result.FailureKind = junitOutcome(reports, plan.Selector, code)
		}
	case isScanner(plan.ResultFormat):
		result.Outcome, result.Scan = scanOutcome(plan, result, output, diagnostics)
	}
	return result, nil
}

// dockerCommand resolves {report_dir} to the report directory that the
// bootstrap creates inside the container.
func dockerCommand(plan VerificationPlan) []string {
	if kind, ok := reportKinds[plan.ResultFormat]; ok {
		return reportCommand(plan.Command, kind.dockerDir)
	}
	return plan.Command
}

func (plan *DockerPlan) removeContainer(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := plan.command(ctx, "rm", "--force", name).Run(); err == nil {
		return nil
	}
	output, err := plan.command(ctx, "ps", "-aq", "--filter", "name=^/"+name+"$").Output()
	if err != nil || strings.TrimSpace(string(output)) != "" {
		return fmt.Errorf("could not confirm cleanup of Docker container %s", name)
	}
	return nil
}

type boundedArchive struct {
	writer    io.Writer
	remaining int
}

func (archive *boundedArchive) Write(data []byte) (int, error) {
	if len(data) > archive.remaining {
		return 0, errors.New("Git export exceeds 128 MiB")
	}
	n, err := archive.writer.Write(data)
	archive.remaining -= n
	return n, err
}
