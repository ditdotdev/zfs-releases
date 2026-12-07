// Copyright Dit 2026
// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/google/go-github/v93/github"
	"golang.org/x/oauth2"
)

var client *github.Client
var ctx = context.Background()

func init() {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: os.Getenv("GITHUB_PAT")},
	)
	tc := oauth2.NewClient(ctx, ts)
	var err error
	client, err = github.NewClient(github.WithHTTPClient(tc))
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to create GitHub client:", err)
		os.Exit(1)
	}
}

func main() {
	var linuxVariant string
	flag.StringVar(&linuxVariant, "l", "linuxVariant", "specify linux variant")
	flag.Parse()
	releases, _, err := client.Repositories.ListReleases(ctx, "actions", "runner-images", &github.ListOptions{PerPage: 100})
	if err != nil {
		return
	}
	kernels := extractKernels(releases, linuxVariant)
	kernels = dedupe(kernels)
	result, _ := json.Marshal(kernels)
	fmt.Println(string(result))
}

// kernelRelease matches an Ubuntu kernel release such as 6.8.0-90-generic or
// 7.0.0-1018-aws.
var kernelRelease = regexp.MustCompile(`\b\d+\.\d+\.\d+-\d+-[a-z][a-z0-9]*\b`)

// extractKernelVersions extracts kernel version strings from a release body.
// It looks for lines containing "Linux kernel version:" or "Kernel Version:"
// and returns every kernel release on them, so a line such as
// "- Kernel Version: 7.0.0-1020-azure (AWS:  7.0.0-1018-aws)" yields both
// kernels and never the surrounding text. Each result is passed unquoted to
// ./build, so it must be a bare kernel release.
func extractKernelVersions(body string) []string {
	var versions []string
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(line, "Linux kernel version:") || strings.Contains(line, "Kernel Version:") {
			versions = append(versions, kernelRelease.FindAllString(line, -1)...)
		}
	}
	return versions
}

// extractKernels filters releases by linuxVariant and extracts kernel versions.
// If linuxVariant contains commas, each comma-separated value is checked independently.
func extractKernels(releases []*github.RepositoryRelease, linuxVariant string) []string {
	var kernels []string
	for _, release := range releases {
		if strings.Contains(linuxVariant, ",") {
			for _, v := range strings.Split(linuxVariant, ",") {
				if strings.Contains(release.GetTagName(), v) {
					kernels = append(kernels, extractKernelVersions(release.GetBody())...)
				}
			}
		} else {
			if strings.Contains(release.GetTagName(), linuxVariant) {
				kernels = append(kernels, extractKernelVersions(release.GetBody())...)
			}
		}
	}
	return kernels
}

// https://go.dev/play/p/iyb97KcftMa
func dedupe(strSlice []string) []string {
	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range strSlice {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}
