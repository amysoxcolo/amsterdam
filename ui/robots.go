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
	"net/http"
	"sync"

	"git.erbosoft.com/amy/amsterdam/agentclass"
	"git.erbosoft.com/amy/amsterdam/database"
	"git.erbosoft.com/amy/amsterdam/util"
	"github.com/labstack/echo/v5"
)

// robotsTxtData is the actual data of the robots.txt file that we serve.
var robotsTxtData []byte = nil

// robotsTxtReady is true if the robots data is ready, false if not.
var robotsTxtReady bool = false

// robotsTxtMutex is the mutex used to sync robot.txt generation.
var robotsTxtMutex sync.Mutex

// generateRobotsTxt generates the data for the robots.txt file.
func generateRobotsTxt(robotBlocks *util.OptionSet) error {
	robotsTxtMutex.Lock()
	defer robotsTxtMutex.Unlock()
	if robotsTxtReady {
		return nil
	}
	sync.OnceFunc(func() {
		database.AmRegisterGlobalPropNotify(database.GlobalRobotBlockFlags, func(int32) {
			robotsTxtMutex.Lock()
			robotsTxtReady = false
			robotsTxtMutex.Unlock()
		})
	})()
	buf := new(bytes.Buffer)
	var err error = nil
	if robotBlocks.Get(database.RobotBlockCodingAgents) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.CodingAgents); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIAssistants) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIAssistants); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIAgents) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIAgents); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockAITrainingCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AITrainingCrawlers); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockAISearchCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AISearchCrawlers); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockAIIngestCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.AIIngestCrawlers); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockSearchCrawlers) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.SearchCrawlers); err != nil {
			return err
		}
	}
	if robotBlocks.Get(database.RobotBlockSEOBots) {
		if err = agentclass.AmWriteRobotsDisallowSection(buf, agentclass.RobotsData.SEOBots); err != nil {
			return err
		}
	}
	err = agentclass.AmWriteRobotsEpilogue(buf)
	if err == nil {
		robotsTxtData = buf.Bytes()
		robotsTxtReady = true
	}
	return err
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
	err = generateRobotsTxt(robotBlocks)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	return c.Blob(http.StatusOK, "text/plain; charset=UTF-8", robotsTxtData)
}
