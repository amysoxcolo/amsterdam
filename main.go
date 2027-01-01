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

// Package main contains the high-level Amsterdam logic.
package main

// Directive generating the Tailwind CSS file.
//go:generate tailwindcss -i ui/styles.css -o ui/static/css/tailwind.css

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"git.erbosoft.com/amy/amsterdam/agentclass"
	"git.erbosoft.com/amy/amsterdam/config"
	"git.erbosoft.com/amy/amsterdam/database"
	"git.erbosoft.com/amy/amsterdam/email"
	"git.erbosoft.com/amy/amsterdam/htmlcheck"
	conf "git.erbosoft.com/amy/amsterdam/services/conference"
	"git.erbosoft.com/amy/amsterdam/ui"
	"git.erbosoft.com/amy/amsterdam/util"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	log "github.com/sirupsen/logrus"
)

// READ_HEADER_TIMEOUT is the timeout value for reading headers in seconds. (Deliberately NOT configurable because this is a security issue)
const READ_HEADER_TIMEOUT = 2

// GRACEFUL_SHUTDOWN_TIMEOUT is the timeout value for a graceful shutdown.
const GRACEFUL_SHUTDOWN_TIMEOUT = 10 * time.Second

// GetAndPost is used to have functions that respond to both GET and POST on a URI.
var GetAndPost = []string{http.MethodGet, http.MethodPost}

// myIPAddress returns the IP address of this computer.
func myIPAddress() net.IP {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP
}

// setupEcho creates, configures, and returns a new Echo instance.
func setupEcho() *echo.Echo {
	e := echo.New()
	e.Logger = slog.New(NewSlogLogrusHandler())
	e.Renderer = &ui.TemplateRenderer{}
	e.HTTPErrorHandler = AmErrorHandler
	e.IPExtractor = config.AmGetConfiguredIPExtractor()
	if !config.CommandLine.DebugPanic {
		e.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{
			StackSize: int(config.GlobalComputedConfig.PanicRecoveryStack),
		}))
	} else {
		log.Warn("WARNING: --debug-panic in effect - DO NOT use this in production!")
	}
	e.Use(AmLoggingMiddleware)

	// set up the rate limiter from the configuration
	rateLimiter := AmSetupRateLimiter()

	// This is the set of all middleware functions used by the UI, as opposed to other things.
	uiset := []echo.MiddlewareFunc{agentclass.AmClassifyInjector, ui.AmRobotFilter, ui.AmSessionStoreInjector, ui.AmContextCreator,
		rateLimiter, ui.AmIPBanTest, ui.AmCookieLoginTest}

	e.RouteNotFound("/*", ui.AmWrap(AmNotFoundHandler), uiset...)
	fs, err := config.AmOpenExternalContentPath()
	if err != nil {
		panic(err)
	}
	if fs != nil {
		e.StaticFS("/ext", fs, agentclass.AmClassifyInjector, ui.AmRobotFilter)
		e.GET("/fext/*", ui.AmWrap(ui.AmStaticFramePage(fs, "/fext/")), uiset...)
	}
	e.Match(GetAndPost, "/TODO/*", ui.AmWrap(NotImplPage), uiset...)
	e.GET("/robots.txt", ui.AmRobotsTxt)
	e.GET("/img/*", ui.AmServeImage, agentclass.AmClassifyInjector, ui.AmRobotFilter)
	e.GET("/images/*", ui.AmServeImage, agentclass.AmClassifyInjector, ui.AmRobotFilter)
	if config.GlobalConfig.Rendering.VeniceCompatibleImageURLs {
		e.GET("/venice/imagedata/:id", ui.AmServeVeniceCompatibleImage, agentclass.AmClassifyInjector, ui.AmRobotFilter)
	}
	e.GET("/static/*", ui.AmStaticFileHandler(), agentclass.AmClassifyInjector, ui.AmRobotFilter)
	e.GET("/go/:postlink", ui.AmWrap(JumpToShortcut), uiset...)

	e.GET("/", ui.AmWrap(TopPage), uiset...)
	e.GET("/about", ui.AmWrap(AboutPage), uiset...)
	e.GET("/policy", ui.AmWrap(PolicyPage), uiset...)
	e.GET("/login", ui.AmWrap(LoginForm), uiset...)
	e.POST("/login", ui.AmWrap(Login), uiset...)
	e.GET("/logout", ui.AmWrap(Logout), uiset...)
	e.GET("/newacct", ui.AmWrap(NewAccountUserAgreement), uiset...)
	e.GET("/newacct2", ui.AmWrap(NewAccountForm), uiset...)
	e.POST("/newacct2", ui.AmWrap(NewAccount), uiset...)
	e.GET("/verify", ui.AmWrap(VerifyEmailForm), uiset...)
	e.POST("/verify", ui.AmWrap(VerifyEMail), uiset...)
	e.GET("/passrecovery/:uid/:auth", ui.AmWrap(PasswordRecovery), uiset...)
	e.GET("/profile", ui.AmWrap(EditProfileForm), uiset...)
	e.POST("/profile", ui.AmWrap(EditProfile), uiset...)
	e.GET("/profile_photo", ui.AmWrap(ProfilePhotoForm), uiset...)
	e.POST("/profile_photo", ui.AmWrap(ProfilePhoto), uiset...)
	e.GET("/find", ui.AmWrap(FindPage), uiset...)
	e.POST("/find", ui.AmWrap(Find), uiset...)
	e.GET("/user/:uname", ui.AmWrap(ShowProfile), uiset...)
	e.POST("/quick_email", ui.AmWrap(QuickEMail), uiset...)
	e.GET("/hotlist", ui.AmWrap(Hotlist), uiset...)
	e.GET("/sideboxes", ui.AmWrap(ManageSideboxes), uiset...)
	e.POST("/sideboxes", ui.AmWrap(AddSidebox), uiset...)
	e.GET("/create_comm", ui.AmWrap(CreateCommunityForm), uiset...)
	e.POST("/create_comm", ui.AmWrap(CreateCommunity), uiset...)
	e.GET("/manage_comm", ui.AmWrap(ManageCommunities), uiset...)
	e.POST("/attachment_upload", ui.AmWrap(conf.AttachmentUpload), uiset...)
	e.GET("/attachment/:post", ui.AmWrap(conf.AttachmentSend), uiset...)
	e.POST("/__invite_send", ui.AmWrap(InviteSend), uiset...)
	sysGroup := e.Group("/sysadmin", uiset...)
	sysGroup.GET("", ui.AmWrap(SysAdminMenu))
	sysGroup.GET("/globals", ui.AmWrap(GlobalPropertiesForm))
	sysGroup.POST("/globals", ui.AmWrap(GlobalPropertiesSet))
	sysGroup.Match(GetAndPost, "/users", ui.AmWrap(UserManagementSearch))
	sysGroup.GET("/users/:uname", ui.AmWrap(UserManagementForm))
	sysGroup.POST("/users/:uname", ui.AmWrap(UserManagementSave))
	sysGroup.GET("/users/:uname/photo", ui.AmWrap(AdminUserPhotoForm))
	sysGroup.POST("/users/:uname/photo", ui.AmWrap(AdminUserPhoto))
	sysGroup.GET("/ipban", ui.AmWrap(IPBanList))
	sysGroup.GET("/ipban/add", ui.AmWrap(AddIPBanForm))
	sysGroup.POST("/ipban/add", ui.AmWrap(AddIPBan))
	sysGroup.Match(GetAndPost, "/audit", ui.AmWrap(SystemAudit))
	sysGroup.Match(GetAndPost, "/import", ui.AmWrap(UserImport))
	sysGroup.GET("/sysstat", ui.AmWrap(SysStats))
	sysGroup.GET("/robots", ui.AmWrap(RobotBlockForm))
	sysGroup.POST("/robots", ui.AmWrap(RobotBlockSave))

	// community group
	uiset2 := make([]echo.MiddlewareFunc, len(uiset), len(uiset)+1)
	copy(uiset2, uiset)
	commGroup := e.Group("/comm/:cid", append(uiset2, ui.AmSetCommunity)...)
	fn := ui.AmWrap(ShowCommunity)
	commGroup.GET("", fn)
	commGroup.GET("/profile", fn)
	commGroup.GET("/join", ui.AmWrap(JoinCommunity))
	commGroup.POST("/join", ui.AmWrap(JoinCommunityWithKey))
	commGroup.GET("/unjoin", ui.AmWrap(UnjoinCommunity("prof")))
	commGroup.GET("/unj", ui.AmWrap(UnjoinCommunity("manage")))
	commGroup.POST("/unjoin", ui.AmWrap(UnjoinCommunityConfirm))
	commGroup.GET("/members", ui.AmWrap(MemberList))
	commGroup.POST("/members", ui.AmWrap(MemberSearch))
	commGroup.GET("/members/export", ui.AmWrap(ExportCommunityMembers))
	commGroup.GET("/invite", ui.AmWrap(InviteToCommunity))
	commGroup.GET("/find", ui.AmWrap(FindPostsPageCommunity))
	commGroup.POST("/find", ui.AmWrap(FindPostsCommunity))
	adminGroup := commGroup.Group("/admin")
	adminGroup.GET("", ui.AmWrap(CommunityAdminMenu))
	adminGroup.GET("/profile", ui.AmWrap(CommunityProfileForm))
	adminGroup.POST("/profile", ui.AmWrap(EditCommunityProfile))
	adminGroup.GET("/logo", ui.AmWrap(CommunityLogoForm))
	adminGroup.POST("/logo", ui.AmWrap(EditCommunityLogo))
	adminGroup.Match(GetAndPost, "/audit", ui.AmWrap(CommunityAudit))
	adminGroup.GET("/category", ui.AmWrap(CommunityCategory))
	adminGroup.Match(GetAndPost, "/members", ui.AmWrap(CommunityMembers))
	adminGroup.GET("/massmail", ui.AmWrap(CommunityEmailForm))
	adminGroup.POST("/massmail", ui.AmWrap(CommunityEmail))
	adminGroup.GET("/delete", ui.AmWrap(DeleteCommunity))

	// conference group
	commGroup.GET("/create_conf", ui.AmWrap(conf.CreateConferenceForm))
	commGroup.POST("/create_conf", ui.AmWrap(conf.CreateConference))
	commGroup.GET("/manage_conf", ui.AmWrap(conf.ManageConferenceList), ui.AmValidateConference)
	commGroup.GET("/manage_conf/del/:confid", ui.AmWrap(conf.ManageDeleteConference), ui.AmValidateConference, ui.AmSetConference)
	commGroup.GET("/conf", ui.AmWrap(conf.Conferences), ui.AmValidateConference)

	confGroup := commGroup.Group("/conf/:confid", ui.AmValidateConference, ui.AmSetConference)
	confGroup.GET("", ui.AmWrap(conf.Topics))
	confGroup.GET("/new_topic", ui.AmWrap(conf.NewTopicForm))
	confGroup.POST("/new_topic", ui.AmWrap(conf.NewTopic))
	confGroup.GET("/find", ui.AmWrap(FindPostsPageConference))
	confGroup.POST("/find", ui.AmWrap(FindPostsConference))
	confGroup.GET("/manage", ui.AmWrap(conf.ConfManage))
	confGroup.POST("/pseud", ui.AmWrap(conf.SetPseud))
	confGroup.GET("/fixseen", ui.AmWrap(conf.ConfFixseen))
	confGroup.GET("/edit", ui.AmWrap(conf.EditConferenceForm))
	confGroup.POST("/edit", ui.AmWrap(conf.EditConference))
	confGroup.GET("/aliases", ui.AmWrap(conf.ConferenceAliasForm))
	confGroup.POST("/aliases", ui.AmWrap(conf.ConferenceAliasAdd))
	confGroup.Match(GetAndPost, "/members", ui.AmWrap(conf.ConferenceMembers))
	confGroup.GET("/custom", ui.AmWrap(conf.ConfCustomForm))
	confGroup.POST("/custom", ui.AmWrap(conf.ConfCustom))
	confGroup.GET("/activity", ui.AmWrap(conf.ConfReports))
	confGroup.GET("/email", ui.AmWrap(conf.ConferenceEmailForm))
	confGroup.POST("/email", ui.AmWrap(conf.ConferenceEmail))
	confGroup.GET("/export", ui.AmWrap(conf.ConferenceExportForm))
	confGroup.POST("/export", ui.AmWrap(conf.ConferenceExport))
	confGroup.Match(GetAndPost, "/import", ui.AmWrap(conf.ConferenceImport))
	confGroup.GET("/delete", ui.AmWrap(conf.DeleteConference))
	confGroup.GET("/hotlist", ui.AmWrap(conf.AddToHotlist))
	confGroup.GET("/invite", ui.AmWrap(InviteToConference))
	confGroup.GET("/r/:topic", ui.AmWrap(conf.ReadPosts), ui.AmSetTopic)
	confGroup.POST("/r/:topic", ui.AmWrap(conf.PostInTopic), ui.AmSetTopic)

	opsGroup := confGroup.Group("/op/:topic", ui.AmSetTopic)
	opsGroup.GET("/find", ui.AmWrap(FindPostsPageTopic))
	opsGroup.POST("/find", ui.AmWrap(FindPostsTopic))
	opsGroup.GET("/hide", ui.AmWrap(conf.HideTopic))
	opsGroup.GET("/freeze", ui.AmWrap(conf.FreezeTopic))
	opsGroup.GET("/archive", ui.AmWrap(conf.ArchiveTopic))
	opsGroup.GET("/stick", ui.AmWrap(conf.StickTopic))
	opsGroup.GET("/delete", ui.AmWrap(conf.DeleteTopic))
	opsGroup.GET("/hide/:msg", ui.AmWrap(conf.HideMessage))
	opsGroup.GET("/scribble/:msg", ui.AmWrap(conf.ScribbleMessage))
	opsGroup.GET("/nuke/:msg", ui.AmWrap(conf.NukeMessage))
	opsGroup.GET("/prune/:msg", ui.AmWrap(conf.PruneMessageAttachment))
	opsGroup.GET("/publish/:msg", ui.AmWrap(conf.PublishMessage))
	opsGroup.GET("/move/:msg", ui.AmWrap(conf.MoveMessageForm))
	opsGroup.POST("/move/:msg", ui.AmWrap(conf.MoveMessage))
	opsGroup.GET("/manage", ui.AmWrap(conf.TopicManage))
	opsGroup.GET("/subscribe", ui.AmWrap(conf.TopicSetSubscribe))
	opsGroup.GET("/invite", ui.AmWrap(InviteToTopic))
	opsGroup.GET("/rmbozo/:uid", ui.AmWrap(conf.TopicRemoveBozo))

	return e
}

// SystemStartTime records the time the system was started.
var SystemStartTime time.Time

// main is Ye Olde Main Function.
func main() {
	SystemStartTime = time.Now()

	// Determine my IP address.
	myIP := myIPAddress()

	// Configure the system.
	config.SetupConfig()
	closer := SetupLogging()
	defer closer()
	dbVersion, closer, err := database.SetupDb()
	if err != nil {
		panic(fmt.Sprintf("Database open failure: %v", err))
	}
	defer closer()
	closer = email.SetupMailSender()
	defer closer()
	htmlcheck.SetupDicts()
	closer = ui.SetupUILayer()
	defer closer()

	// Set up to trap SIGINT/SIGTERM and shut down gracefully
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx = context.WithValue(ctx, util.CONTEXTVAL_NAME, "main")

	// Set up the background pool.
	ui.AmStartBackground(ctx)

	// Set up Echo.
	e := setupEcho()

	// Audit the startup
	database.AmStoreAudit(database.AmNewAudit(database.AuditStartup, 0, myIP.String(),
		fmt.Sprintf("version=%s", config.AMSTERDAM_VERSION), fmt.Sprintf("database=%s", dbVersion)))
	defer func() {
		// Audit the shutdown
		database.AmStoreAudit(database.AmNewAudit(database.AuditShutdown, 0, myIP.String()))
	}()

	// Set up the start configuration.
	sconf := echo.StartConfig{
		Address:         config.GlobalComputedConfig.Listen,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: GRACEFUL_SHUTDOWN_TIMEOUT,
		OnShutdownError: func(err error) {
			log.Errorf("OnShutdownError: SHUTDOWN FAILURE: %v", err)
		},
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadTimeout = time.Duration(config.GlobalConfig.Tuning.Timeouts.HttpRead) * time.Second
			s.WriteTimeout = time.Duration(config.GlobalConfig.Tuning.Timeouts.HttpWrite) * time.Second
			s.IdleTimeout = time.Duration(config.GlobalConfig.Tuning.Timeouts.HttpIdle) * time.Second
			s.ReadHeaderTimeout = READ_HEADER_TIMEOUT * time.Second
			return nil
		},
	}

	stime := time.Since(SystemStartTime)
	log.Infof("*** Amsterdam %s startup sequence completed in %v", config.AMSTERDAM_VERSION, stime)

	// Start server
	go func() {
		if err := sconf.Start(ctx, e); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Errorf("ABNORMAL SHUTDOWN: %v", err)
		}
	}()

	// Wait for the context to be done, when the server is shut down.
	<-ctx.Done()
	stime = time.Since(SystemStartTime)
	log.Infof("*** Amsterdam shut down (ran %v) ***", stime)
}
