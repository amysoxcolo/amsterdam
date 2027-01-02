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
	"fmt"
	"uuid"
)

type serviceEntry struct {
	info *ServiceInfo
}

type communityServiceEntry struct {
	serviceEntry
	vtable CommunityServiceVTable
}

type serviceDomainEntry struct {
	domainid uuid.UUID
	services []*serviceEntry
	byUUID   map[uuid.UUID]*serviceEntry
	byId     map[string]*serviceEntry
	seqOrder []*serviceEntry
}

var domainsList []*serviceDomainEntry
var domainsByUUID map[uuid.UUID]*serviceDomainEntry

func init() {
	domainsList = make([]*serviceDomainEntry, 1)

	d := new(serviceDomainEntry{
		domainid: DOMID_COMMUNITY,
		services: make([]*serviceEntry, 0),
	})
	domainsList[0] = d

	domainsByUUID = make(map[uuid.UUID]*serviceDomainEntry)
	for i, d := range domainsList {
		domainsByUUID[d.domainid] = domainsList[i]
	}
}

var _discoveryFuncs = make([]ServiceDiscoveryFunc, 0, 8)

func AmRegisterServiceDiscovery(f ServiceDiscoveryFunc) {
	_discoveryFuncs = append(_discoveryFuncs, f)
}

func AmInitServices() {
	for _, f := range _discoveryFuncs {
		info, setup := f()
		switch info.DomainUUID {
		case DOMID_COMMUNITY:
			ntry := new(communityServiceEntry{
				info: info,
			})
			sde := domainsByUUID[DOMID_COMMUNITY]
		default:
			panic(fmt.Sprintf("AmInitServices: unknown domain %s", info.DomainUUID.String()))
		}
	}
}
