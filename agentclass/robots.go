/*
 * Amsterdam Web Communities System
 * Copyright (c) 2025-2026 Erbosoft Metaverse Design Solutions, All Rights Reserved
 *
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * SPDX-License-Identifier: MPL-2.0
 */
// Package agentclass contains support for agent request classification.
package agentclass

import (
	_ "embed"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// RobotsDataStruct holds the lists of robots to be blocked.
type RobotsDataStruc struct {
	CodingAgents       []string `yaml:"codingAgents"`       // list of coding agetnts
	AIAssistants       []string `yaml:"aiAssistants"`       // list of AI assistants
	AIAgents           []string `yaml:"aiAgents"`           // list of AI agents
	AITrainingCrawlers []string `yaml:"aiTrainingCrawlers"` // list of AI training crawlers
	AISearchCrawlers   []string `yaml:"aiSearchCrawlers"`   // list of AI search crawlers
	AIIngestCrawlers   []string `yaml:"aiIngestCrawlers"`   // list of AI ingest crawlers
	SearchCrawlers     []string `yaml:"searchCrawlers"`     // list of search crawlers
	SEOBots            []string `yaml:"seoBots"`            // list of SEO bots
}

//go:embed robots.yaml
var initRobotsData []byte

// RobotsData holds the global data retrieved from robots.yaml.
var RobotsData RobotsDataStruc

// init loads the robots data.
func init() {
	if err := yaml.Unmarshal(initRobotsData, &RobotsData); err != nil {
		panic(err) // can't happen
	}
}

// writeDisallowEntry writes a single "disallow" section for a specific agent.
func writeDisallowEntry(w io.Writer, userAgent string) error {
	_, err := fmt.Fprintf(w, "User-agent: %s\nDisallow: /\n\n", userAgent)
	return err
}

// AmWriteRobotsDisallowSection writes a section full of "disallow" entries.
func AmWriteRobotsDisallowSection(w io.Writer, list []string) error {
	for _, agent := range list {
		if err := writeDisallowEntry(w, agent); err != nil {
			return err
		}
	}
	return nil
}

// AmWriteRobotsEpilogue writes the "epilogue" to robots.txt, including any sitemap lines.
func AmWriteRobotsEpilogue(w io.Writer, siteMap ...string) error {
	_, err := io.WriteString(w, "User-agent: *\nAllow: /\n")
	for _, m := range siteMap {
		_, err = fmt.Fprintf(w, "\nSitemap: %s\n", m)
		if err != nil {
			break
		}
	}
	return err
}
