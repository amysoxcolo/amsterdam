/*
 * Amsterdam Web Communities System
 * Copyright (c) 2025 Erbosoft Metaverse Design Solutions, All Rights Reserved
 *
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * SPDX-License-Identifier: MPL-2.0
 */

// Package ui holds the support for the Amsterdam user interface, wrapping Echo and Jet templates.
package ui

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"sync"

	"git.erbosoft.com/amy/amsterdam/agentclass"
	"git.erbosoft.com/amy/amsterdam/database"
	"git.erbosoft.com/amy/amsterdam/util"
	"github.com/labstack/echo/v5"
)

// EBLOCKEDROBOT is the error message for a robot that gets blocked.
var EBLOCKEDROBOT = errors.New("robot blocked by site filter settings")

// ENOCLASSIF is the error message for no classification data being found.
var ENOCLASSIF = errors.New("no classification data found")

// robotsTxtData is the actual data of the robots.txt file that we serve.
var robotsTxtData []byte = nil

// robotsTxtReady is true if the robots data is ready, false if not.
var robotsTxtReady bool = false

// robotsTxtMutex is the mutex used to sync robot.txt generation.
var robotsTxtMutex sync.Mutex

// robotsTxtInit is the initializer that registers a property listener.
var robotsTxtInit = sync.OnceFunc(func() {
	database.AmRegisterGlobalPropNotify(database.GlobalRobotBlockFlags, func(int32) {
		robotsTxtMutex.Lock()
		robotsTxtReady = false
		robotsTxtMutex.Unlock()
	})
})

// generateRobotsTxt generates the data for the robots.txt file.
func generateRobotsTxt(robotBlocks *util.OptionSet) ([]byte, error) {
	robotsTxtMutex.Lock()
	defer robotsTxtMutex.Unlock()
	if robotsTxtReady {
		return robotsTxtData, nil
	}
	robotsTxtInit()
	buf := new(bytes.Buffer)
	var err error = nil
	if robotBlocks.Get(database.RobotBlockCodingAgents) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.CodingAgents); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIAssistants) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIAssistants); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIAgents) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIAgents); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockAITrainingCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AITrainingCrawlers); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockAISearchCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AISearchCrawlers); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIIngestCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIIngestCrawlers); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockSearchCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.SearchCrawlers); err != nil {
			return nil, err
		}
	}
	if robotBlocks.Get(database.RobotBlockSEOBots) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.SEOBots); err != nil {
			return nil, err
		}
	}
	err = agentclass.AmWriteRobotsEpilogue(buf)
	if err == nil {
		robotsTxtData = buf.Bytes()
		robotsTxtReady = true
	}
	return robotsTxtData, err
}

// AmRobotsTxt serves the robots.txt file.
func AmRobotsTxt(c *echo.Context) error {
	g, err := database.AmGlobals(c.Request().Context())
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	robotBlocks, err := g.RobotBlock(c.Request().Context())
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	b, err := generateRobotsTxt(robotBlocks)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Blob(http.StatusOK, "text/plain; charset=UTF-8", b)
}

// loadRobotFlags loads the robot filter flags.
func loadRobotFlags(ctx context.Context) (*util.OptionSet, error) {
	g, err := database.AmGlobals(ctx)
	if err != nil {
		return nil, err
	}
	return g.RobotBlock(ctx)
}

// rf_flags is the cached robot filter flags.
var rf_flags *util.OptionSet = nil

// rf_flagMutex is the mutex protecting rf_flags.
var rf_flagMutex sync.Mutex

// rf_init is the function that registers a property listener.
var rf_init = sync.OnceFunc(func() {
	database.AmRegisterGlobalPropNotify(database.GlobalRobotBlockFlags, func(int32) {
		rf_flagMutex.Lock()
		rf_flags = nil
		rf_flagMutex.Unlock()
	})
})

// AmRobotFilter is middleware that filters out robots as specified in the configuration.
func AmRobotFilter(next echo.HandlerFunc) echo.HandlerFunc {
	rf_init()

	return func(c *echo.Context) error {
		// Get our cached flags.
		var f *util.OptionSet
		var err error = nil
		rf_flagMutex.Lock()
		if rf_flags == nil {
			rf_flags, err = loadRobotFlags(c.Request().Context())
		}
		f = rf_flags
		rf_flagMutex.Unlock()

		// Check classification data against filter flags.
		if err == nil {
			rawClassif := c.Get("classif")
			if rawClassif != nil {
				classif := rawClassif.(*agentclass.Classification)
				switch classif.Category {
				case "agent":
					switch classif.Kind {
					case "coding":
						if f.Get(database.RobotFilterCodingAgents) {
							err = EBLOCKEDROBOT
						}
					case "assistant":
						if f.Get(database.RobotFilterAIAssistants) {
							err = EBLOCKEDROBOT
						}
					case "browser":
						if f.Get(database.RobotFilterAIAgents) {
							err = EBLOCKEDROBOT
						}
					}
				case "ai-crawler":
					switch classif.Kind {
					case "training":
						if f.Get(database.RobotFilterAITrainingCrawlers) {
							err = EBLOCKEDROBOT
						}
					case "ai-search":
						if f.Get(database.RobotFilterAISearchCrawlers) {
							err = EBLOCKEDROBOT
						}
					case "ingest":
						if f.Get(database.RobotFilterAIIngestCrawlers) {
							err = EBLOCKEDROBOT
						}
					}
				case "crawler":
					if classif.Kind == "search" && f.Get(database.RobotFilterSearchCrawlers) {
						err = EBLOCKEDROBOT
					}
				case "bot":
					if classif.Kind == "seo" && f.Get(database.RobotFilterSEOBots) {
						err = EBLOCKEDROBOT
					}
				}
			} else {
				err = ENOCLASSIF
			}
		}

		// Output blocking error if we blocked it.
		if err != nil {
			code := http.StatusInternalServerError
			if errors.Is(err, EBLOCKEDROBOT) {
				code = http.StatusForbidden
			}
			return c.String(code, err.Error())
		}

		return next(c)
	}
}
