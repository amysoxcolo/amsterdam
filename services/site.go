/*
 * Amsterdam Web Communities System
 * Copyright (c) 2025-2027 Erbosoft Metaverse Design Solutions, All Rights Reserved
 *
 * This Source Code Form is subject to the terms of the Mozilla Public
 * License, v. 2.0. If a copy of the MPL was not distributed with this
 * file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * SPDX-License-Identifier: MPL-2.0
 */

// Package services contains common code and definitions for all services.
package services

type ServiceSite interface {
	// no entries
}

type CommunityServiceSite interface {
	ServiceSite
	// no additional entries
}

type ServiceSetupFunc func(ServiceSite) error
