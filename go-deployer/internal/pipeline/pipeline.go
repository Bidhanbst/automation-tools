package pipeline

import (
	"deploymentTool/internal/build"
	"deploymentTool/internal/config"
	"deploymentTool/internal/docker"
	"deploymentTool/internal/git"
	"deploymentTool/internal/kube"
	"fmt"
)

func Run(cfg *config.Config) error {
	workdir := "/tmp/app"
	if err := git.Clone(cfg.RepoURL, cfg.Branch, workdir); err != nil {
		return err
	}
	if err := build.Build(workdir); err != nil {
		return err
	}
	image := fmt.Sprintf("%s:%s", cfg.ImageName, cfg.ImageTag)
	if err := docker.BuildImage(image); err != nil {
		return err
	}
	if err := docker.PushImage(image); err != nil {
		return err
	}
	if err := kube.Deploy(cfg.Namespace, cfg.Deployment, image); err != nil {
		return err
	}
	if err := kube.Wait(cfg.Namespace, cfg.Deployment); err != nil {
		kube.Rollback(cfg.Namespace, cfg.Deployment)
		return err
	}
	return nil
}
