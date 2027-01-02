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

import (
	"context"
	"uuid"

	"git.erbosoft.com/amy/amsterdam/database"
	"git.erbosoft.com/amy/amsterdam/util"
	"github.com/jmoiron/sqlx"
)

// ServiceInfo holds the static information about a service.
type ServiceInfo struct {
	DomainUUID         uuid.UUID // the UUID of the service's domain
	ServiceUUID        uuid.UUID // the UUID of the service
	ServiceIDString    string    // the ID string of the service
	LegacyIndex        int       // "legacy" index
	Default            bool      // is service attached by default?
	Locked             bool      // is service non-detachable?
	RequiresPermission string    // permission required to access service
	RequiresRole       string    // role required to access service
	LinkSequence       int       // sequence for the service's link in a menu
	Link               string    // the link to the service
	Title              string    // the title of the service
}

// ServiceVTable contains methods that must be implemented by each service.
type ServiceVTable interface {
	// no entries
}

// CommunityServiceVTable contains methods that must be implemented by each community service.
type CommunityServiceVTable interface {
	ServiceVTable
	OnNewCommunity(context.Context, *sqlx.Tx, *database.Community) error
	OnDeleteCommunity(context.Context, *sqlx.Tx, int32, *util.WorkerPool) error
	OnUserJoinCommunity(context.Context, *sqlx.Tx, *database.Community, *database.User) error
	OnUserLeaveCommunity(context.Context, *sqlx.Tx, *database.Community, *database.User) error
}

// DOMID_COMMUNITY is the domain ID for all community services.
var DOMID_COMMUNITY = uuid.MustParse("d400ab92-bc55-4e1c-a23a-fc5875cb4862")

// ServiceDiscoveryFunc is the function that gets called to "discover" services linked into the code.
type ServiceDiscoveryFunc func() (*ServiceInfo, ServiceSetupFunc)

// -- the following may be temporary --

// SearchUserFieldMap maps field names to search field indexes.
var SearchUserFieldMap = map[string]int{
	"name":  database.SearchUserFieldName,
	"descr": database.SearchUserFieldDescription,
	"first": database.SearchUserFieldFirstName,
	"last":  database.SearchUserFieldLastName,
}

// SearchUserOperMap maps operator names to search operator indices.
var SearchUserOperMap = map[string]int{
	"st": database.SearchUserOperPrefix,
	"in": database.SearchUserOperSubstring,
	"re": database.SearchUserOperRegex,
}
