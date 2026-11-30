package pipelineSteps

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"

	"github.com/kunalvirwal/shogun-cd/internal/pipeline/triggers"
	"github.com/kunalvirwal/shogun-cd/internal/target"
	"github.com/pkg/sftp"
)

// ExecSteps are only valid for target type server

type SyncStep struct {
	Name        string          `yaml:"name,omitempty"`
	TriggerWhen []triggers.Kind `yaml:"triggerWhen,omitempty"`
	TargetName  string          `yaml:"targetName"` // [TODO]: change this to pointer if needed
	Files       []FileUpdate    `yaml:"files"`
}

type FileUpdate struct {
	Dst string `yaml:"dst"`
	Src string `yaml:"src"`
}

func (*SyncStep) Type() string {
	return SyncType
}

func (ss *SyncStep) TriggerKinds() []triggers.Kind {
	return ss.TriggerWhen
}

func (ss *SyncStep) TargetInstance() string {
	return ss.TargetName
}

func (ss *SyncStep) Validate() error {
	seenTriggers := make(map[triggers.Kind]struct{}, len(ss.TriggerWhen))
	for _, trigger := range ss.TriggerWhen {
		if !triggers.IsValid(trigger) {
			return fmt.Errorf("invalid triggerWhen value: %s", trigger)
		}
		if _, exists := seenTriggers[trigger]; exists {
			return fmt.Errorf("duplicate triggerWhen value: %s", trigger)
		}
		seenTriggers[trigger] = struct{}{}
	}

	if ss.TargetName == "" {
		return errors.New("sync target cannot be empty")
	}

	return nil

}

func (ss *SyncStep) Execute(ctx context.Context, deps *StepDeps) (string, error) {
	deps.GitService.LockRepo()
	defer deps.GitService.UnlockRepo()

	var output string
	// Validate target
	targetInstance, exists := deps.Targets[ss.TargetName]
	if !exists {
		return deps.Logger.LogShogunError(output, "Target not found: %s", ss.TargetName)
	}
	if targetInstance.Metadata.Type != target.ServerType {
		return deps.Logger.LogShogunError(output, "Sync step can only be executed on server type targets. Target %s is of type %s", ss.TargetName, targetInstance.Metadata.Type)
	}

	client, err := deps.SSHManager.GetClient(ss.TargetName)
	// No client or dead client, create a new one
	if err != nil {
		sshkey, err := deps.SecretService.FetchSecret(ctx, targetInstance.Spec.AccessSecret)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to fetch secret for target %s: %v", ss.TargetName, err)
		}
		client, err = deps.SSHManager.NewClient(targetInstance.Metadata.Name, targetInstance.Spec.Host, targetInstance.Spec.Port, targetInstance.Spec.User, []byte(sshkey))
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to create SSH client for target %s: %v", ss.TargetName, err)
		}
	}

	sftpclient, err := sftp.NewClient(client)
	if err != nil {
		return deps.Logger.LogShogunError(output, "Failed to create SFTP client for target %s: %v", ss.TargetName, err)
	}
	defer sftpclient.Close()

	for _, file := range ss.Files {
		src, err := deps.ResolveString(ctx, file.Src)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to resolve variable(s) for source path %s: %v", file.Src, err)
		}
		dst, err := deps.ResolveString(ctx, file.Dst)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to resolve variable(s) for destination path %s: %v", file.Dst, err)
		}

		srcFile, err := os.Open(filepath.Join(deps.GitService.GetRepoRoot(), src))
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to read file %s: %v", file.Src, err)
		}

		dir := path.Dir(dst)
		if err := sftpclient.MkdirAll(dir); err != nil {
			return deps.Logger.LogShogunError(output, "Failed to create remote directory %s: %v", dir, err)
		}
		tmpFile, err := sftpclient.Create(dst + ".tmp")
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to create remote temp file %s: %v", file.Dst+".tmp", err)
		}
		_, err = io.Copy(tmpFile, srcFile)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to copy file %s to %s: %v", file.Src, file.Dst+".tmp", err)
		}
		srcFile.Close()
		tmpFile.Close()
		_ = sftpclient.Remove(dst)
		err = sftpclient.Rename(dst+".tmp", dst)
		if err != nil {
			return deps.Logger.LogShogunError(output, "Failed to rename remote file %s: %v", file.Dst+".tmp", err)
		}
		output = deps.Logger.LogShogunInfo(output, "Successfully synced file %s to %s", file.Src, file.Dst)
	}

	deps.Logger.Log("Executed sync step")
	return output, nil
}
