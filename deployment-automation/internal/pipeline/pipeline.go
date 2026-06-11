package pipeline

import (
	"deployment-automation/internal/build"
	"deployment-automation/internal/config"
	"deployment-automation/internal/docker"
	"deployment-automation/internal/git"
	"deployment-automation/internal/kube"
	"fmt"
)

func Run(cfg *config.Config) error {
	workdir := "/Users/bidhanbastola/all/workspace/tmp"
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
	if err := kube.Deploy(cfg.Namespace, cfg.DeploymentName, image); err != nil {
		return err
	}
	if err := kube.Wait(cfg.Namespace, cfg.DeploymentName); err != nil {
		kube.RollBack(cfg.Namespace, cfg.DeploymentName)
		return err
	}
	return nil
}
