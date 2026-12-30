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
// The database package contains database management and storage logic.
package database

import (
	"context"
	"database/sql"
	"sync"

	"git.erbosoft.com/amy/amsterdam/util"
)

// Globals contains the global data.
type Globals struct {
	Mutex                   sync.Mutex
	Version                 string `db:"version"`
	PostsPerPage            int32  `db:"posts_per_page"`
	OldPostsAtTop           int32  `db:"old_posts_at_top"`
	MaxSearchPage           int32  `db:"max_search_page"`
	MaxCommunityMemberPage  int32  `db:"max_comm_mbr_page"`
	MaxConferenceMemberPage int32  `db:"max_conf_mbr_page"`
	FrontPagePosts          int32  `db:"fp_posts"`
	NumAuditPage            int32  `db:"num_audit_page"`
	CommunityCreateLevel    int32  `db:"comm_create_lvl"`
	flags                   *util.OptionSet
	robotBlock              *util.OptionSet
}

// GlobalProperties contains global property entries.
type GlobalProperties struct {
	Index int32  `db:"ndx"`
	Data  string `db:"data"`
}

// Global property indexes defined.
const (
	GlobalPropFlags       = int32(0)
	GlobalRobotBlockFlags = int32(1)
)

// Global flag indexes defined.
const (
	GlobalFlagPicturesInPosts = uint(0)
	GlobalFlagNoCategories    = uint(1)
)

// Robot-blocking flags defined.
const (
	RobotBlockCodingAgents       = uint(0)
	RobotBlockAIAssistants       = uint(1)
	RobotBlockAIAgents           = uint(2)
	RobotBlockAITrainingCrawlers = uint(3)
	RobotBlockAISearchCrawlers   = uint(4)
	RobotBlockAIIngestCrawlers   = uint(5)
	RobotBlockSearchCrawlers     = uint(6)
	RobotBlockSEOBots            = uint(7)
	// indexes 8-11 reserved for future use
	RobotFilterCodingAgents       = uint(12)
	RobotFilterAIAssistants       = uint(13)
	RobotFilterAIAgents           = uint(14)
	RobotFilterAITrainingCrawlers = uint(15)
	RobotFilterAISearchCrawlers   = uint(16)
	RobotFilterAIIngestCrawlers   = uint(17)
	RobotFilterSearchCrawlers     = uint(18)
	RobotFilterSEOBots            = uint(19)
	// indexes 20-23 reserved for future use
)

// GlobalPropNotify is a function that can be called when the value of a global property changes.
type GlobalPropNotify func(int32)

// theGlobals contains the singleton instance of Globals.
var theGlobals *Globals = nil

// globalsMutex controls access to theGlobals.
var globalsMutex sync.Mutex

// globalProps is the global properties store.
var globalProps map[int32]string = make(map[int32]string)

// globalNotifies is the map of global property notification functions.
var globalNotifies map[int32][]GlobalPropNotify = make(map[int32][]GlobalPropNotify)

// globalPropMutex controls access to globalProps.
var globalPropMutex sync.Mutex

// Clone clones the entire global state.
func (g *Globals) Clone() *Globals {
	rc := &Globals{
		Version:                 g.Version,
		PostsPerPage:            g.PostsPerPage,
		OldPostsAtTop:           g.OldPostsAtTop,
		MaxSearchPage:           g.MaxSearchPage,
		MaxCommunityMemberPage:  g.MaxCommunityMemberPage,
		MaxConferenceMemberPage: g.MaxConferenceMemberPage,
		FrontPagePosts:          g.FrontPagePosts,
		NumAuditPage:            g.NumAuditPage,
		CommunityCreateLevel:    g.CommunityCreateLevel,
		flags:                   nil,
	}
	return rc
}

// Flags returns the global flags.
func (g *Globals) Flags(ctx context.Context) (*util.OptionSet, error) {
	g.Mutex.Lock()
	defer g.Mutex.Unlock()
	if g.flags == nil {
		s, err := AmGetGlobalProperty(ctx, GlobalPropFlags)
		if err != nil {
			return nil, err
		}
		g.flags = util.OptionSetFromString(s)
	}
	return g.flags, nil
}

// SaveFlags saves off the global flags.
func (g *Globals) SaveFlags(ctx context.Context, f *util.OptionSet) error {
	s := f.AsString()
	g.Mutex.Lock()
	defer g.Mutex.Unlock()
	err := AmSetGlobalProperty(ctx, GlobalPropFlags, s)
	if err == nil {
		g.flags = f
	}
	return err
}

// RobotBlock returns the robot-blocking flags.
func (g *Globals) RobotBlock(ctx context.Context) (*util.OptionSet, error) {
	g.Mutex.Lock()
	defer g.Mutex.Unlock()
	if g.robotBlock == nil {
		s, err := AmGetGlobalProperty(ctx, GlobalRobotBlockFlags)
		if err != nil {
			return nil, err
		}
		g.robotBlock = util.OptionSetFromString(s)
	}
	return g.robotBlock, nil
}

func (g *Globals) SaveRobotBlock(ctxt context.Context, f *util.OptionSet) error {
	s := f.AsString()
	g.Mutex.Lock()
	defer g.Mutex.Unlock()
	err := AmSetGlobalProperty(ctxt, GlobalRobotBlockFlags, s)
	if err == nil {
		g.robotBlock = f
	}
	return err
}

// AmGlobals returns trhe pointer to the singleton Globals instance.
func AmGlobals(ctx context.Context) (*Globals, error) {
	globalsMutex.Lock()
	defer globalsMutex.Unlock()
	if theGlobals == nil {
		g := new(Globals)
		if err := amdb.GetContext(ctx, g, "SELECT * FROM globals"); err != nil {
			return nil, err
		}
		theGlobals = g
	}
	return theGlobals, nil
}

// AmReplaceGlobals writes the globals to the database and replaces the instance.
func AmReplaceGlobals(ctx context.Context, ng *Globals) error {
	globalsMutex.Lock()
	defer globalsMutex.Unlock()
	_, err := amdb.NamedExecContext(ctx, `UPDATE globals SET posts_per_page = :posts_per_page, old_posts_at_top = :old_posts_at_top, max_search_page = :max_search_page,
		max_comm_mbr_page = :max_comm_mbr_page, max_conf_mbr_page = :max_conf_mbr_page, fp_posts = :fp_posts, num_audit_page = :num_audit_page,
		comm_create_lvl = :comm_create_lvl`, ng)
	if err != nil {
		return err
	}
	ng.Version = theGlobals.Version
	ng.flags = nil
	theGlobals = ng
	return nil
}

/* AmGetGlobalProperty returns the value of a global property.
 * Parameters:
 *     ctx - Standard Go context value.
 *     index - The index of the property to retrieve.
 * Returns:
 *     Value of the property, or empty string.
 *     Standard Go error status.
 */
func AmGetGlobalProperty(ctx context.Context, index int32) (string, error) {
	globalPropMutex.Lock()
	defer globalPropMutex.Unlock()
	var err error = nil
	rc, ok := globalProps[index]
	if !ok {
		err := amdb.GetContext(ctx, &rc, "SELECT data FROM propglobal WHERE ndx = ?", index)
		switch err {
		case nil:
			globalProps[index] = rc
		case sql.ErrNoRows:
			rc = ""
			err = nil
		}
	}
	return rc, err
}

/* AmSetGlobalProperty sets the value of a global property.
 * Parameters:
 *     ctx - Standard Go context value.
 *     index - The index of the property to set.
 *     value - The value of the property to set.
 * Returns:
 *     Standard Go error status.
 */
func AmSetGlobalProperty(ctx context.Context, index int32, value string) error {
	globalPropMutex.Lock()
	defer globalPropMutex.Unlock()
	oldVal, updateMode := globalProps[index]
	if !updateMode {
		var tmpdata string
		err := amdb.GetContext(ctx, &tmpdata, "SELECT data FROM propglobal WHERE ndx = ?", index)
		switch err {
		case nil:
			updateMode = true
		case sql.ErrNoRows:
			updateMode = false
		default:
			return err
		}
	}
	if updateMode && oldVal == value {
		return nil
	}
	var err error = nil
	if updateMode {
		_, err = amdb.ExecContext(ctx, "UPDATE propglobal SET data = ? WHERE ndx = ?", value, index)
	} else {
		_, err = amdb.ExecContext(ctx, "INSERT INTO propglobal (ndx, data) VALUES (?, ?)", index, value)
	}
	if err == nil {
		globalProps[index] = value
		if nfy, ok := globalNotifies[index]; ok {
			for _, nf := range nfy {
				nf(index)
			}
		}
	}
	return err
}

// AmRegisterGlobalPropNotify registers a function to be called when the value of a global property is changed.
func AmRegisterGlobalPropNotify(index int32, nf GlobalPropNotify) {
	globalPropMutex.Lock()
	defer globalPropMutex.Unlock()
	nfy, ok := globalNotifies[index]
	if ok {
		globalNotifies[index] = append(nfy, nf)
	} else {
		a := make([]GlobalPropNotify, 1)
		a[0] = nf
		globalNotifies[index] = a
	}
}
