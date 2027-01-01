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

// Package ui holds the support for the Amsterdam user interface, wrapping Echo and Jet templates.
package ui

import (
	"errors"
	"net/http"
	"slices"

	"github.com/labstack/echo/v5"
)

// EBUTTON is the standard error for an unknown button.
var EBUTTON error = errors.New("invalid or unknown button pressed")

// EINVAL is the standard error for an invalid parameter.
var EINVAL error = errors.New("invalid parameter to operation")

// ELOGIN is the standard error for not being logged in
var ELOGIN error = errors.New("you are not logged in")

// ENOPERM is the standard "not permitted" error message.
var ENOPERM *echo.HTTPError = echo.NewHTTPError(http.StatusForbidden, "you are not permitted to perform this operation")

// ENOACCESS is the standard "no access" error message.
var ENOACCESS *echo.HTTPError = echo.NewHTTPError(http.StatusForbidden, "you are not permitted to access this page")

// EPARAM is an error for no parameters being specified.
var EPARAM error = errors.New("no parameters specified")

// SetupUILayer sets up the UI layer, and returns a function to close it down again.
func SetupUILayer() func() {
	exitfuncs := make([]func(), 0, 2)
	setupTemplates()
	setupDialogs()
	setupMenus()
	setupMessageBoxes()
	setupResources()
	exitfuncs = append(exitfuncs, setupSessionManager())
	exitfuncs = append(exitfuncs, setupContext())
	return func() {
		slices.Reverse(exitfuncs)
		for _, f := range exitfuncs {
			f()
		}
	}
}
