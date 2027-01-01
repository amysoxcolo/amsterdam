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

// Package main contains the high-level Amsterdam logic.
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"time"

	"git.erbosoft.com/amy/amsterdam/database"
	"git.erbosoft.com/amy/amsterdam/exports"
	svc "git.erbosoft.com/amy/amsterdam/services"
	"git.erbosoft.com/amy/amsterdam/ui"
	"git.erbosoft.com/amy/amsterdam/util"
	"github.com/CloudyKit/jet/v6"
	"github.com/dustin/go-humanize"
	log "github.com/sirupsen/logrus"
)

/* SysAdminMenu renders the system administration menu.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func SysAdminMenu(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	menu := ui.AmMenu("sysadmin")
	ctxt.VarMap().Set("menu", menu)
	ctxt.VarMap().Set("defs", make(map[string]bool))
	ctxt.SetFrameTitle(menu.Title)
	return "framed", "menu.jet"
}

/* GlobalPropertiesForm displays the global properties editing form.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func GlobalPropertiesForm(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	dlg, err := ui.AmLoadDialog("globalprops")
	if err != nil {
		return "error", err
	}
	dlg.Field("search_items").SetInt(int(ctxt.Globals().MaxSearchPage))
	dlg.Field("fp_posts").SetInt(int(ctxt.Globals().FrontPagePosts))
	dlg.Field("audit_recs").SetInt(int(ctxt.Globals().NumAuditPage))
	dlg.Field("create_lvl").SetLevel(uint16(ctxt.Globals().CommunityCreateLevel))
	dlg.Field("comm_mbrs").SetInt(int(ctxt.Globals().MaxCommunityMemberPage))
	dlg.Field("no_cats").SetChecked(ctxt.GlobalFlags().Get(database.GlobalFlagNoCategories))
	dlg.Field("posts_page").SetInt(int(ctxt.Globals().PostsPerPage))
	dlg.Field("old_posts").SetInt(int(ctxt.Globals().OldPostsAtTop))
	dlg.Field("conf_mbrs").SetInt(int(ctxt.Globals().MaxConferenceMemberPage))
	dlg.Field("pic_in_post").SetChecked(ctxt.GlobalFlags().Get(database.GlobalFlagPicturesInPosts))
	return dlg.Render(ctxt)
}

/* GlobalPropertiesSet resets the global properties.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func GlobalPropertiesSet(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	dlg, err := ui.AmLoadDialog("globalprops")
	if err != nil {
		return "error", err
	}
	dlg.LoadFromForm(ctxt)
	b := dlg.WhichButton(ctxt)
	if b == "cancel" {
		return "redirect", "/sysadmin"
	} else if b != "update" {
		return dlg.RenderError(ctxt, ui.EBUTTON.Error())
	}

	gl, err := database.AmGlobals(ctxt.Ctx())
	if err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl = gl.Clone()
	var n int
	if n, err = dlg.Field("search_items").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.MaxSearchPage = int32(n)
	if n, err = dlg.Field("fp_posts").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.FrontPagePosts = int32(n)
	if n, err = dlg.Field("audit_recs").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.NumAuditPage = int32(n)
	gl.CommunityCreateLevel = int32(dlg.Field("create_lvl").GetLevel())
	if n, err = dlg.Field("comm_mbrs").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.MaxCommunityMemberPage = int32(n)
	if n, err = dlg.Field("posts_page").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.PostsPerPage = int32(n)
	if n, err = dlg.Field("old_posts").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.OldPostsAtTop = int32(n)
	if n, err = dlg.Field("conf_mbrs").ValueInt(); err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	gl.MaxConferenceMemberPage = int32(n)

	flags, err := gl.Flags(ctxt.Ctx())
	if err != nil {
		return dlg.RenderError(ctxt, err.Error())
	}
	flags.Set(database.GlobalFlagNoCategories, dlg.Field("no_cats").IsChecked())
	flags.Set(database.GlobalFlagPicturesInPosts, dlg.Field("pic_in_post").IsChecked())

	err = database.AmReplaceGlobals(ctxt.Ctx(), gl)
	if err == nil {
		err = gl.SaveFlags(ctxt.Ctx(), flags)
	}
	if err != nil {
		return "error", err
	}
	return "redirect", "/sysadmin"
}

/* UserManagementSearch displays the user management page and performs searches.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func UserManagementSearch(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	field := "name"
	oper := "st"
	term := ""
	ofs := 0
	doSearch := false
	listMax := int(ctxt.Globals().MaxSearchPage)
	if ctxt.Verb() == "POST" {
		field = ctxt.FormField("field")
		oper = ctxt.FormField("oper")
		term = ctxt.FormField("term")
		ofsStr := ctxt.FormField("ofs")
		if n, err := strconv.Atoi(ofsStr); err == nil {
			ofs = n
		}
		if ctxt.FormFieldIsSet("prev") {
			ofs = max(0, ofs-listMax)
		} else if ctxt.FormFieldIsSet("next") {
			ofs += listMax
		}
		doSearch = true
	}
	ctxt.VarMap().Set("field", field)
	ctxt.VarMap().Set("oper", oper)
	ctxt.VarMap().Set("term", term)
	ctxt.VarMap().Set("ofs", ofs)
	if doSearch {
		ulist, total, err := database.AmSearchUsers(ctxt.Ctx(), svc.SearchUserFieldMap[field], svc.SearchUserOperMap[oper], term, ofs, listMax)
		if err == nil {
			resultLine := ""
			if len(ulist) == 0 {
				resultLine = "None found"
			} else {
				resultLine = fmt.Sprintf("Displaying %d-%d of %d", ofs+1, ofs+len(ulist), total)
			}
			ctxt.VarMap().Set("resultHeader", resultLine)
			if len(ulist) > 0 {
				ctxt.VarMap().Set("resultList", ulist)
				if ofs > 0 {
					ctxt.VarMap().Set("resultShowPrev", true)
				}
				if (ofs + listMax) < total {
					ctxt.VarMap().Set("resultShowNext", true)
				}
			}
		} else {
			ctxt.VarMap().Set("errorMessage", err.Error())
		}
	}
	ctxt.SetFrameTitle("User Account Management")
	return "framed", "admin_users.jet"
}

/* UserManagementForm displays the form for modifying a user.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func UserManagementForm(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	user, err := database.AmGetUserByName(ctxt.Ctx(), ctxt.URLParam("uname"), nil)
	if err != nil {
		return "error", err
	}

	dlg, err := ui.AmLoadDialog("admin_user")
	if err == nil {
		dlg.SetTargetUser(user)
		if database.AmTestPermission("Global.DesignatePFY", ctxt.CurrentUser().BaseLevel) {
			// only the BOFH can designate a user as a PFY!
			dlg.Field("base_lvl").Param = "Global.UserLevelsPFY"
		}
		var ci *database.ContactInfo
		ci, err = user.ContactInfo(ctxt.Ctx())
		if err == nil {
			var prefs *database.UserPrefs
			prefs, err = user.Prefs(ctxt.Ctx())
			if err == nil {
				dlg.Field("user").Value = user.Username
				dlg.Field("remind").Value = user.PassReminder
				dlg.Field("base_lvl").SetLevel(user.BaseLevel)
				dlg.Field("verify_email").SetChecked(user.VerifyEMail)
				dlg.Field("lockout").SetChecked(user.Lockout)
				dlg.Field("nophoto").SetChecked(user.FlagValue(ctxt.Ctx(), database.UserFlagDisallowSetPhoto))
				dlg.Field("prefix").SetVal(ci.Prefix)
				dlg.Field("first").SetVal(ci.GivenName)
				dlg.Field("mid").SetVal(ci.MiddleInit)
				dlg.Field("last").SetVal(ci.FamilyName)
				dlg.Field("suffix").SetVal(ci.Suffix)
				dlg.Field("company").SetVal(ci.Company)
				dlg.Field("addr1").SetVal(ci.Addr1)
				dlg.Field("addr2").SetVal(ci.Addr2)
				dlg.Field("pvt_addr").SetChecked(ci.PrivateAddr)
				dlg.Field("loc").SetVal(ci.Locality)
				dlg.Field("reg").SetVal(ci.Region)
				dlg.Field("pcode").SetVal(ci.PostalCode)
				dlg.Field("country").SetVal(ci.Country)
				dlg.Field("phone").SetVal(ci.Phone)
				dlg.Field("mobile").SetVal(ci.Mobile)
				dlg.Field("pvt_phone").SetChecked(ci.PrivatePhone)
				dlg.Field("fax").SetVal(ci.Fax)
				dlg.Field("pvt_fax").SetChecked(ci.PrivateFax)
				dlg.Field("email").SetVal(ci.Email)
				dlg.Field("pvt_email").SetChecked(ci.PrivateEmail)
				dlg.Field("url").SetVal(ci.URL)
				dlg.Field("dob").SetDate(user.DOB)
				dlg.Field("descr").SetVal(user.Description)
				dlg.Field("photo").Value = userPhotoURL(ci)
				dlg.Field("pic_in_post").SetChecked(user.FlagValue(ctxt.Ctx(), database.UserFlagPicturesInPosts))
				dlg.Field("no_mass_mail").SetChecked(user.FlagValue(ctxt.Ctx(), database.UserFlagMassMailOptOut))
				dlg.Field("locale").Value = prefs.ReadLocale()
				dlg.Field("tz").Value = prefs.TimeZoneID
				return dlg.Render(ctxt)
			}
		}
	}
	return "error", err
}

/* UserManagementSave saves the profile data of the user.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func UserManagementSave(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	user, err := database.AmGetUserByName(ctxt.Ctx(), ctxt.URLParam("uname"), nil)
	if err != nil {
		return "error", err
	}

	dlg, err := ui.AmLoadDialog("admin_user")
	if err == nil {
		dlg.SetTargetUser(user)
		if database.AmTestPermission("Global.DesignatePFY", ctxt.CurrentUser().BaseLevel) {
			// only the BOFH can designate a user as a PFY!
			dlg.Field("base_lvl").Param = "Global.UserLevelsPFY"
		}
		dlg.LoadFromForm(ctxt)
		action := dlg.WhichButton(ctxt)
		if action == "cancel" { // Cancel button pressed
			return "redirect", "/sysadmin/users"
		}
		if action == "update" {
			err = dlg.Validate()
			if err != nil {
				return dlg.RenderError(ctxt, err.Error())
			}
			var ci *database.ContactInfo
			ci, err = user.ContactInfo(ctxt.Ctx())
			if err == nil {
				var prefs *database.UserPrefs
				prefs, err = user.Prefs(ctxt.Ctx())
				if err == nil && user.Username != dlg.Field("user").Value {
					u2, e := database.AmGetUserByName(ctxt.Ctx(), dlg.Field("user").Value, nil)
					if e == nil && u2 != nil {
						err = errors.New("user name is already in use")
					}
				}
				if err == nil && !(dlg.Field("pass1").IsEmpty() && dlg.Field("pass2").IsEmpty()) {
					p1 := dlg.Field("pass1").Value
					if p1 == dlg.Field("pass2").Value {
						err = user.ChangePassword(ctxt.Ctx(), p1, ctxt.CurrentUser(), ctxt.RemoteIP())
					} else {
						err = errors.New("passwords do not match")
					}
				}
				if err == nil {
					nci := ci.Clone()
					nci.Prefix = dlg.Field("prefix").ValPtr()
					nci.GivenName = dlg.Field("first").ValPtr()
					nci.MiddleInit = dlg.Field("mid").ValPtr()
					nci.FamilyName = dlg.Field("last").ValPtr()
					nci.Suffix = dlg.Field("suffix").ValPtr()
					nci.Company = dlg.Field("company").ValPtr()
					nci.Addr1 = dlg.Field("addr1").ValPtr()
					nci.Addr2 = dlg.Field("addr2").ValPtr()
					nci.PrivateAddr = dlg.Field("pvt_addr").IsChecked()
					nci.Locality = dlg.Field("loc").ValPtr()
					nci.Region = dlg.Field("reg").ValPtr()
					nci.PostalCode = dlg.Field("pcode").ValPtr()
					nci.Country = dlg.Field("country").ValPtr()
					nci.Phone = dlg.Field("phone").ValPtr()
					nci.Mobile = dlg.Field("mobile").ValPtr()
					nci.PrivatePhone = dlg.Field("pvt_phone").IsChecked()
					nci.Fax = dlg.Field("fax").ValPtr()
					nci.PrivateFax = dlg.Field("pvt_fax").IsChecked()
					nci.Email = dlg.Field("email").ValPtr()
					nci.PrivateEmail = dlg.Field("pvt_email").IsChecked()
					nci.URL = dlg.Field("url").ValPtr()
					_, err = nci.Save(ctxt.Ctx(), ctxt.CurrentUser(), ctxt.RemoteIP())
					ci = nci
				}
				if err == nil {
					nprefs := prefs.Clone()
					nprefs.WriteLocale(dlg.Field("locale").Value)
					nprefs.TimeZoneID = dlg.Field("tz").Value
					err = nprefs.Save(ctxt.Ctx(), user, ctxt.CurrentUser(), ctxt.RemoteIP())
				}
				if err == nil {
					var f *util.OptionSet
					f, err = user.Flags(ctxt.Ctx())
					if err == nil {
						nf := f.Clone()
						nf.Set(database.UserFlagPicturesInPosts, dlg.Field("pic_in_post").IsChecked())
						nf.Set(database.UserFlagMassMailOptOut, dlg.Field("no_mass_mail").IsChecked())
						nf.Set(database.UserFlagDisallowSetPhoto, dlg.Field("nophoto").IsChecked())
						err = user.SaveFlags(ctxt.Ctx(), nf)
					}
				}
				if err == nil && user.Username != dlg.Field("user").Value {
					err = user.SetUsername(ctxt.Ctx(), dlg.Field("user").Value, ctxt.CurrentUser(), ctxt.RemoteIP())
				}
				if err == nil {
					err = user.SetProfileData(ctxt.Ctx(), dlg.Field("remind").Value, dlg.Field("dob").AsDate(), dlg.Field("descr").ValPtr(),
						ctxt.CurrentUser(), ctxt.RemoteIP())
				}
				if err == nil {
					err = user.SetSecurityData(ctxt.Ctx(), dlg.Field("base_lvl").GetLevel(), dlg.Field("lockout").IsChecked(),
						dlg.Field("verify_email").IsChecked(), ctxt.CurrentUser(), ctxt.RemoteIP())
				}
				if err == nil {
					return "redirect", "/sysadmin/users"
				}
			}
		}
		return dlg.RenderError(ctxt, ui.EBUTTON.Error())
	}
	return "error", err
}

/* AdminUserPhotoForm displays the form for editing the user's photo.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func AdminUserPhotoForm(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	user, err := database.AmGetUserByName(ctxt.Ctx(), ctxt.URLParam("uname"), nil)
	if err != nil {
		return "error", err
	}
	ci, err := user.ContactInfo(ctxt.Ctx())
	if err == nil {
		ctxt.VarMap().Set("target", "")
		ctxt.VarMap().Set("username", user.Username)
		ctxt.VarMap().Set("postUrl", fmt.Sprintf("/sysadmin/users/%s/photo", user.Username))
		ctxt.VarMap().Set("photo_url", userPhotoURL(ci))
		ctxt.SetFrameTitle("Upload User Photo for: " + user.Username)
		return "framed", "photo_upload.jet"
	}
	return "error", err
}

/* AdminUserPhoto handles processing the user's photo.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func AdminUserPhoto(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	user, err := database.AmGetUserByName(ctxt.Ctx(), ctxt.URLParam("uname"), nil)
	if err != nil {
		return "error", err
	}
	ci, err := user.ContactInfo(ctxt.Ctx())
	if err != nil {
		return "error", err
	}
	if ctxt.FormFieldIsSet("cancel") {
		return "redirect", fmt.Sprintf("/sysadmin/users/%s", user.Username)
	}
	if ctxt.FormFieldIsSet("upload") {
		file, err := ctxt.FormFile("thepic")
		if err == nil {
			var imageData []byte
			var mimeType string
			imageData, mimeType, err = ui.AmProcessUploadedImage(file, ui.UserPhotoWidth, ui.UserPhotoHeight,
				ui.UserPhotoMaxBytes)
			if err == nil {
				var img *database.ImageStore
				img, err = database.AmStoreImage(ctxt.Ctx(), database.ImageTypeUserPhoto, user.Uid, mimeType, imageData)
				if err == nil {
					photourl := fmt.Sprintf("/img/store/%d", img.ImgId)
					ci.PhotoURL = &photourl
					_, err = ci.Save(ctxt.Ctx(), ctxt.CurrentUser(), ctxt.RemoteIP())
					if err == nil {
						return "redirect", fmt.Sprintf("/sysadmin/users/%s", user.Username)
					}
				}
			}
		}
		ctxt.VarMap().Set("errorMessage", err.Error())
		ctxt.VarMap().Set("target", "")
		ctxt.VarMap().Set("username", user.Username)
		ctxt.VarMap().Set("postUrl", fmt.Sprintf("/sysadmin/users/%s/photo", user.Username))
		ctxt.VarMap().Set("photo_url", userPhotoURL(ci))
		ctxt.SetFrameTitle("Upload User Photo for: " + user.Username)
		return "framed", "photo_upload.jet"
	}
	if ctxt.FormFieldIsSet("remove") {
		purl := ci.PhotoURL
		happy := false
		if purl == nil || *purl == "" {
			// this is a no-op
			return "redirect", fmt.Sprintf("/sysadmin/users/%s", user.Username)
		}
		if strings.HasPrefix(*purl, "/img/store/") {
			id, err := strconv.Atoi((*purl)[11:])
			if err != nil {
				return "error", err
			}
			defer func() {
				if happy {
					ctxt.Background().Submit(func(ctx context.Context) {
						err := database.AmDeleteImage(ctx, int32(id))
						if err != nil {
							log.Errorf("unable to delete image ID %d: %v", id, err)
						}
					})
				}
			}()
		}
		ci.PhotoURL = nil
		_, err := ci.Save(ctxt.Ctx(), ctxt.CurrentUser(), ctxt.RemoteIP())
		if err != nil {
			return "error", err
		}
		happy = true
		return "redirect", fmt.Sprintf("/sysadmin/users/%s", user.Username)
	}
	return "error", ui.EBUTTON
}

// templateIPtoString converts an IP address in terms of "low" and "high" 64-bit values to a string.
func templateIPtoString(a jet.Arguments) reflect.Value {
	low := a.Get(0).Convert(reflect.TypeFor[uint64]()).Interface().(uint64)
	high := a.Get(1).Convert(reflect.TypeFor[uint64]()).Uint()
	v4 := a.Get(2).Convert(reflect.TypeFor[bool]()).Bool()
	return reflect.ValueOf(database.AmIPToString(low, high, v4))
}

/* IPBanList displays the IP address ban list and allows modification.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func IPBanList(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	if ctxt.HasParameter("t") {
		// toggle enable status
		id := ctxt.QueryParamInt("t", -1)
		if id > 0 {
			ipb, err := database.AmGetIPBan(ctxt.Ctx(), int32(id))
			if err == nil {
				err = ipb.SetEnable(ctxt.Ctx(), !(ipb.Enable))
			}
			if err != nil {
				ctxt.VarMap().Set("errorMessage", err.Error())
			}
		}
	} else if ctxt.HasParameter("r") {
		// delete entry
		id := ctxt.QueryParamInt("r", -1)
		if id > 0 {
			ipb, err := database.AmGetIPBan(ctxt.Ctx(), int32(id))
			if err == nil {
				err = ipb.Delete(ctxt.Ctx())
			}
			if err != nil {
				ctxt.VarMap().Set("errorMessage", err.Error())
			}
		}
	}

	ipbans, err := database.AmListIPBans(ctxt.Ctx())
	if err != nil {
		return "error", err
	}
	usernames := make([]string, len(ipbans))
	ipv4 := make([]bool, len(ipbans))
	for i, ipb := range ipbans {
		user, err := database.AmGetUser(ctxt.Ctx(), ipb.BlockByUid)
		if err != nil {
			return "error", err
		}
		usernames[i] = user.Username
		ipv4[i] = ipb.IsV4()
	}
	ctxt.VarMap().Set("ipbans", ipbans)
	ctxt.VarMap().Set("usernames", usernames)
	ctxt.VarMap().Set("ipv4", ipv4)
	ctxt.VarMap().SetFunc("IPtoString", templateIPtoString)
	ctxt.SetFrameTitle("Manage IP Address Bans")
	return "framed", "manage_ipban.jet"
}

/* AddIPBanForm displays the form for adding a banned IP address.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func AddIPBanForm(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	dlg, err := ui.AmLoadDialog("ipban")
	if err != nil {
		return "error", err
	}
	dlg.Field("mask").Value = "255.255.255.255"
	dlg.Field("etime").SetInt(1)
	dlg.Field("eunit").Value = "D"
	return dlg.Render(ctxt)
}

/* AddIPBan adds a new banned IP address.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func AddIPBan(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}
	dlg, err := ui.AmLoadDialog("ipban")
	if err != nil {
		return "error", err
	}
	dlg.LoadFromForm(ctxt)
	btn := dlg.WhichButton(ctxt)
	if btn == "cancel" {
		return "redirect", "/sysadmin/ipban"
	} else if btn != "add" {
		return "error", ui.EBUTTON
	}
	err = dlg.Validate()
	if err == nil {
		theAddress := net.ParseIP(dlg.Field("address").Value)
		isIPv4 := (theAddress.To4() != nil)
		var theMask net.IP
		maskStr := dlg.Field("mask").Value
		if maskStr[0:1] == "/" {
			maskbits, err := strconv.Atoi(maskStr[1:])
			if err != nil {
				return dlg.RenderError(ctxt, fmt.Sprintf("invalid CIDR value: %v", err))
			}
			if isIPv4 {
				if maskbits > (net.IPv4len * 8) {
					return dlg.RenderError(ctxt, fmt.Sprintf("invalid CIDR value: %v", err))
				}
				maskbits += (net.IPv6len - net.IPv4len) * 8
			} else {
				if maskbits > (net.IPv6len * 8) {
					return dlg.RenderError(ctxt, fmt.Sprintf("invalid CIDR value: %v", err))
				}
			}
			tmp := net.CIDRMask(maskbits, net.IPv6len*8)
			theMask = net.IP(tmp)
			log.Debugf("computed mask value: %s", theMask.String())
		} else {
			theMask = net.ParseIP(maskStr)
			check := (theMask.To4() != nil)
			if check != isIPv4 {
				return dlg.RenderError(ctxt, fmt.Sprintf("inconsistent mask value: %s", maskStr))
			}
			a := 0
			b := 0
			if isIPv4 {
				a, b = net.IPMask(theMask.To4()).Size()
			} else {
				a, b = net.IPMask(theMask).Size()
			}
			if a == 0 && b == 0 {
				return dlg.RenderError(ctxt, fmt.Sprintf("not a valid mask value: %s", maskStr))
			}
			log.Debugf("parsed and vetted mask value: %s", theMask.String())
		}

		var expires *time.Time = nil
		if dlg.Field("echeck").IsChecked() {
			n, err := dlg.Field("etime").ValueInt()
			if err != nil {
				return dlg.RenderError(ctxt, fmt.Sprintf("invalid time value: %s", dlg.Field("etime").Value))
			}
			v := time.Now()
			switch dlg.Field("eunit").Value {
			case "D":
				v = v.AddDate(0, 0, n)
			case "W":
				v = v.AddDate(0, 0, n*7)
			case "M":
				v = v.AddDate(0, n, 0)
			case "Y":
				v = v.AddDate(n, 0, 0)
			}
			v = v.UTC()
			expires = &v
		}
		err = database.AmAddIPBan(ctxt.Ctx(), theAddress, theMask, expires, dlg.Field("msg").Value, ctxt.CurrentUser())
		if err == nil {
			return "redirect", "/sysadmin/ipban"
		}
	}
	return dlg.RenderError(ctxt, err.Error())
}

/* SystemAudit displays the system audit loga.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func SystemAudit(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	ofs := 0
	maxRecs := ctxt.Globals().NumAuditPage
	if ctxt.Verb() == "POST" {
		pofs, err := ctxt.FormFieldInt("ofs")
		if err == nil {
			ofs = pofs
			if ctxt.FormFieldIsSet("prev") {
				ofs = max(0, ofs-int(maxRecs))
			} else if ctxt.FormFieldIsSet("next") {
				ofs += int(maxRecs)
			}
		}
	}

	auditRecs, total, err := database.AmListAuditRecords(ctxt.Ctx(), nil, ofs, int(maxRecs))
	if err != nil {
		return "error", err
	}

	descr := make([]string, len(auditRecs))
	userName := make([]string, len(auditRecs))
	communityName := make([]string, len(auditRecs))
	for i, ar := range auditRecs {
		descr[i] = database.AmAuditText(int(ar.Event))
		if ar.Uid > 0 {
			user, err := database.AmGetUser(ctxt.Ctx(), ar.Uid)
			if err != nil {
				userName[i] = fmt.Sprintf("<<%v>>", err)
			} else {
				userName[i] = user.Username
			}
		} else {
			userName[i] = ""
		}
		if ar.CommId > 0 {
			comm, err := database.AmGetCommunity(ctxt.Ctx(), ar.CommId)
			if err != nil {
				communityName[i] = fmt.Sprintf("<<%v>>", err)
			} else {
				communityName[i] = comm.Name
			}
		} else {
			communityName[i] = ""
		}
	}

	ctxt.VarMap().Set("backLink", "/sysadmin")
	ctxt.VarMap().Set("selfLink", "/sysadmin/audit")
	ctxt.VarMap().Set("total", total)
	ctxt.VarMap().Set("ofs", ofs)
	ctxt.VarMap().Set("auditRecords", auditRecs)
	ctxt.VarMap().Set("descr", descr)
	ctxt.VarMap().Set("user", userName)
	ctxt.VarMap().Set("community", communityName)
	if ofs > 0 {
		ctxt.VarMap().Set("showPrev", true)
	}
	if ofs+int(maxRecs) < total {
		ctxt.VarMap().Set("showNext", true)
	}
	ctxt.SetFrameTitle("System Audit Records")
	return "framed", "audit.jet"
}

/* UserImport handles importing user accounts.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func UserImport(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	if ctxt.Verb() == "GET" {
		ctxt.SetFrameTitle("Import User Accounts")
		return "framed", "import_users.jet"
	}

	if ctxt.FormFieldIsSet("cancel") {
		return "redirect", "/sysadmin"
	} else if !ctxt.FormFieldIsSet("upload") {
		return "error", ui.EBUTTON
	}

	importData, err := ctxt.FormFile("idata")
	if err != nil {
		ctxt.VarMap().Set("errorMessage", err.Error())
		ctxt.SetFrameTitle("Import User Accounts")
		return "framed", "import_users.jet"
	}

	start := time.Now()
	f, err := importData.Open()
	if err != nil {
		ctxt.VarMap().Set("errorMessage", err.Error())
		ctxt.SetFrameTitle("Import User Accounts")
		return "framed", "import_users.jet"
	}
	count, scroll, err := exports.VIUImportUserList(ctxt.Ctx(), f, ctxt.CurrentUser(), ctxt.RemoteIP())
	f.Close()
	log.Infof("import users operation completed in %v", time.Since(start))
	if err != nil {
		ctxt.VarMap().Set("errorMessage", err.Error())
		ctxt.SetFrameTitle("Import User Accounts")
		return "framed", "import_users.jet"
	}

	ctxt.VarMap().Set("backLink", "/sysadmin")
	ctxt.VarMap().Set("headline", fmt.Sprintf("%d user(s) were imported successfully.", count))
	ctxt.VarMap().Set("scroll", scroll)
	ctxt.SetFrameTitle("Import Results")
	return "framed", "import_results.jet"
}

/* SysStats displays system statistics.
 * Parameters:
 *     ctxt - The AmContext for the request.
 * Returns:
 *     Command string dictating what to be rendered.
 *     Data as a parameter for the command string.
 */
func SysStats(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	mstat := new(runtime.MemStats)
	runtime.ReadMemStats(mstat)
	ctxt.VarMap().Set("mstat", mstat)
	ctxt.VarMap().Set("numgo", runtime.NumGoroutine())
	ctxt.VarMap().Set("uptime", time.Since(SystemStartTime).String())
	ctxt.VarMap().Set("memAlloc", humanize.IBytes(mstat.Alloc))
	ctxt.VarMap().Set("memTotalAlloc", humanize.IBytes(mstat.TotalAlloc))
	ctxt.VarMap().Set("memSys", humanize.IBytes(mstat.Sys))
	ctxt.VarMap().Set("memHeapAlloc", humanize.IBytes(mstat.HeapAlloc))
	ctxt.VarMap().Set("memHeapSys", humanize.IBytes(mstat.HeapSys))
	ctxt.VarMap().Set("memHeapIdle", humanize.IBytes(mstat.HeapIdle))
	ctxt.VarMap().Set("memHeapInuse", humanize.IBytes(mstat.HeapInuse))
	ctxt.VarMap().Set("memHeapReleased", humanize.IBytes(mstat.HeapReleased))
	ctxt.VarMap().Set("memStackInuse", humanize.IBytes(mstat.StackInuse))
	ctxt.VarMap().Set("memStackSys", humanize.IBytes(mstat.StackSys))
	ctxt.VarMap().Set("memMSpanInuse", humanize.IBytes(mstat.MSpanInuse))
	ctxt.VarMap().Set("memMSpanSys", humanize.IBytes(mstat.MSpanSys))
	ctxt.VarMap().Set("memMCacheInuse", humanize.IBytes(mstat.MCacheInuse))
	ctxt.VarMap().Set("memMCacheSys", humanize.IBytes(mstat.MCacheSys))
	ctxt.VarMap().Set("memBuckHashSys", humanize.IBytes(mstat.BuckHashSys))
	ctxt.VarMap().Set("memGCSys", humanize.IBytes(mstat.GCSys))
	ctxt.VarMap().Set("memOtherSys", humanize.IBytes(mstat.OtherSys))
	ctxt.VarMap().Set("memLastGCTime", time.Unix(0, int64(mstat.LastGC)).Format(time.RFC3339))
	ctxt.VarMap().Set("memTotalPause", fmt.Sprintf("%.3f ms", float64(mstat.PauseTotalNs)/1000/1000))
	ctxt.VarMap().Set("memGCPercent", fmt.Sprintf("%.5f%%", float64(mstat.GCCPUFraction)*100))
	ctxt.SetFrameTitle("System Statistics")
	return "framed", "sysstat.jet"
}

func RobotBlockForm(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	g, err := database.AmGlobals(ctxt.Ctx())
	if err != nil {
		return "error", err
	}
	rb, err := g.RobotBlock(ctxt.Ctx())
	if err != nil {
		return "error", err
	}

	ctxt.VarMap().Set("blockCodingAgent", rb.Get(database.RobotBlockCodingAgents))
	ctxt.VarMap().Set("blockAIAssistant", rb.Get(database.RobotBlockAIAssistants))
	ctxt.VarMap().Set("blockAIAgent", rb.Get(database.RobotBlockAIAgents))
	ctxt.VarMap().Set("blockAITrainingCrawler", rb.Get(database.RobotBlockAITrainingCrawlers))
	ctxt.VarMap().Set("blockAISearchCrawler", rb.Get(database.RobotBlockAISearchCrawlers))
	ctxt.VarMap().Set("blockAIIngestCrawler", rb.Get(database.RobotBlockAIIngestCrawlers))
	ctxt.VarMap().Set("blockSearchCrawler", rb.Get(database.RobotBlockSearchCrawlers))
	ctxt.VarMap().Set("blockSEOBot", rb.Get(database.RobotBlockSEOBots))

	ctxt.VarMap().Set("filterCodingAgent", rb.Get(database.RobotFilterCodingAgents))
	ctxt.VarMap().Set("filterAIAssistant", rb.Get(database.RobotFilterAIAssistants))
	ctxt.VarMap().Set("filterAIAgent", rb.Get(database.RobotFilterAIAgents))
	ctxt.VarMap().Set("filterAITrainingCrawler", rb.Get(database.RobotFilterAITrainingCrawlers))
	ctxt.VarMap().Set("filterAISearchCrawler", rb.Get(database.RobotFilterAISearchCrawlers))
	ctxt.VarMap().Set("filterAIIngestCrawler", rb.Get(database.RobotFilterAIIngestCrawlers))
	ctxt.VarMap().Set("filterSearchCrawler", rb.Get(database.RobotFilterSearchCrawlers))
	ctxt.VarMap().Set("filterSEOBot", rb.Get(database.RobotFilterSEOBots))

	ctxt.SetFrameTitle("Robot Blocking Settings")
	return "framed", "robotblock.jet"
}

func RobotBlockSave(ctxt ui.AmContext) (string, any) {
	if !database.AmTestPermission("Global.SysAdminAccess", ctxt.CurrentUser().BaseLevel) {
		return "error", ui.ENOACCESS
	}

	if ctxt.FormFieldIsSet("cancel") {
		return "redirect", "/sysadmin"
	}
	if !ctxt.FormFieldIsSet("update") {
		return "error", ui.EBUTTON
	}

	g, err := database.AmGlobals(ctxt.Ctx())
	if err != nil {
		return "error", err
	}

	rb := util.NewOptionSet()
	rb.Set(database.RobotBlockCodingAgents, len(ctxt.FormField("b_codingagent")) > 0)
	rb.Set(database.RobotBlockAIAssistants, len(ctxt.FormField("b_aiassistant")) > 0)
	rb.Set(database.RobotBlockAIAgents, len(ctxt.FormField("b_aiagent")) > 0)
	rb.Set(database.RobotBlockAITrainingCrawlers, len(ctxt.FormField("b_aitrainingcrawler")) > 0)
	rb.Set(database.RobotBlockAISearchCrawlers, len(ctxt.FormField("b_aisearchcrawler")) > 0)
	rb.Set(database.RobotBlockAIIngestCrawlers, len(ctxt.FormField("b_aiingestcrawler")) > 0)
	rb.Set(database.RobotBlockSearchCrawlers, len(ctxt.FormField("b_searchcrawler")) > 0)
	rb.Set(database.RobotBlockSEOBots, len(ctxt.FormField("b_seobot")) > 0)

	rb.Set(database.RobotFilterCodingAgents, len(ctxt.FormField("f_codingagent")) > 0)
	rb.Set(database.RobotFilterAIAssistants, len(ctxt.FormField("f_aiassistant")) > 0)
	rb.Set(database.RobotFilterAIAgents, len(ctxt.FormField("f_aiagent")) > 0)
	rb.Set(database.RobotFilterAITrainingCrawlers, len(ctxt.FormField("f_aitrainingcrawler")) > 0)
	rb.Set(database.RobotFilterAISearchCrawlers, len(ctxt.FormField("f_aisearchcrawler")) > 0)
	rb.Set(database.RobotFilterAIIngestCrawlers, len(ctxt.FormField("f_aiingestcrawler")) > 0)
	rb.Set(database.RobotFilterSearchCrawlers, len(ctxt.FormField("f_searchcrawler")) > 0)
	rb.Set(database.RobotFilterSEOBots, len(ctxt.FormField("f_seobot")) > 0)

	err = g.SaveRobotBlock(ctxt.Ctx(), rb)
	if err != nil {
		return "error", err
	}
	return "redirect", "/sysadmin"
}
