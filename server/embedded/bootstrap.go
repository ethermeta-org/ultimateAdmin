package embedded

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ethermeta-org/ultimateAdmin/server/config"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/initialize"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	systemSvc "github.com/ethermeta-org/ultimateAdmin/server/service/system"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	adminRoleID    uint = 888
	operatorRoleID uint = 889
	viewerRoleID   uint = 890

	defaultJWTExpires  = "7d"
	defaultJWTBuffer   = "1d"
	defaultJWTIssuer   = "ultimateController"
	defaultAdminUser   = "admin"
	jwtSecretFileName  = "jwt.secret"
	jwtSecretByteCount = 32
	jwtSecretHexLen    = jwtSecretByteCount * 2
	initPasswordFile   = "initial-admin-password.txt"
	initPasswordLength = 16
	initPassAlphabet   = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789!@#$%^&*"

	dataDirPerm    os.FileMode = 0o700
	secretFilePerm os.FileMode = 0o600

	defaultCaptchaLength         = 6
	defaultCaptchaWidth          = 240
	defaultCaptchaHeight         = 80
	defaultOpenCaptchaAttempts   = 5
	defaultOpenCaptchaTimeoutSec = 3600

	sqliteMaxIdleConns = 1
	sqliteMaxOpenConns = 1
)

type apiSeed struct {
	Path     string
	Method   string
	Group    string
	Desc     string
	Operator bool
	Viewer   bool
}

var systemAPISeeds = []apiSeed{
	{Path: "/jwt/jsonInBlacklist", Method: "POST", Group: "jwt", Desc: "登出/作废JWT", Operator: true, Viewer: true},
	{Path: "/user/admin_register", Method: "POST", Group: "user", Desc: "创建用户"},
	{Path: "/user/changePassword", Method: "POST", Group: "user", Desc: "修改自身密码", Operator: true, Viewer: true},
	{Path: "/user/setUserAuthority", Method: "POST", Group: "user", Desc: "切换当前角色", Operator: true, Viewer: true},
	{Path: "/user/deleteUser", Method: "DELETE", Group: "user", Desc: "删除用户"},
	{Path: "/user/setUserInfo", Method: "PUT", Group: "user", Desc: "更新用户信息"},
	{Path: "/user/setSelfInfo", Method: "PUT", Group: "user", Desc: "更新自身信息", Operator: true, Viewer: true},
	{Path: "/user/setUserAuthorities", Method: "POST", Group: "user", Desc: "设置用户角色列表"},
	{Path: "/user/resetPassword", Method: "POST", Group: "user", Desc: "重置用户密码"},
	{Path: "/user/setSelfSetting", Method: "PUT", Group: "user", Desc: "保存个人偏好", Operator: true, Viewer: true},
	{Path: "/user/getUserList", Method: "POST", Group: "user", Desc: "分页查询用户"},
	{Path: "/user/getUserInfo", Method: "GET", Group: "user", Desc: "获取当前用户信息", Operator: true, Viewer: true},
	{Path: "/menu/addBaseMenu", Method: "POST", Group: "menu", Desc: "新增菜单"},
	{Path: "/menu/addMenuAuthority", Method: "POST", Group: "menu", Desc: "绑定角色菜单"},
	{Path: "/menu/deleteBaseMenu", Method: "POST", Group: "menu", Desc: "删除菜单"},
	{Path: "/menu/updateBaseMenu", Method: "POST", Group: "menu", Desc: "更新菜单"},
	{Path: "/menu/setMenuRoles", Method: "POST", Group: "menu", Desc: "设置菜单关联角色"},
	{Path: "/menu/getMenu", Method: "POST", Group: "menu", Desc: "获取用户动态菜单", Operator: true, Viewer: true},
	{Path: "/menu/getMenuList", Method: "POST", Group: "menu", Desc: "获取菜单列表"},
	{Path: "/menu/getBaseMenuTree", Method: "POST", Group: "menu", Desc: "获取基础菜单树"},
	{Path: "/menu/getMenuAuthority", Method: "POST", Group: "menu", Desc: "获取角色菜单"},
	{Path: "/menu/getBaseMenuById", Method: "POST", Group: "menu", Desc: "获取菜单详情"},
	{Path: "/menu/getMenuRoles", Method: "GET", Group: "menu", Desc: "获取菜单关联角色"},
	{Path: "/authority/createAuthority", Method: "POST", Group: "authority", Desc: "创建角色"},
	{Path: "/authority/deleteAuthority", Method: "POST", Group: "authority", Desc: "删除角色"},
	{Path: "/authority/updateAuthority", Method: "PUT", Group: "authority", Desc: "更新角色"},
	{Path: "/authority/copyAuthority", Method: "POST", Group: "authority", Desc: "拷贝角色"},
	{Path: "/authority/setDataAuthority", Method: "POST", Group: "authority", Desc: "设置数据权限"},
	{Path: "/authority/setRoleUsers", Method: "POST", Group: "authority", Desc: "设置角色关联用户"},
	{Path: "/authority/getAuthorityList", Method: "POST", Group: "authority", Desc: "获取角色列表"},
	{Path: "/authority/getUsersByAuthority", Method: "GET", Group: "authority", Desc: "获取角色关联用户"},
	{Path: "/authorityBtn/getAuthorityBtn", Method: "POST", Group: "authorityBtn", Desc: "获取按钮权限"},
	{Path: "/authorityBtn/setAuthorityBtn", Method: "POST", Group: "authorityBtn", Desc: "设置按钮权限"},
	{Path: "/authorityBtn/canRemoveAuthorityBtn", Method: "POST", Group: "authorityBtn", Desc: "校验按钮删除"},
	{Path: "/casbin/updateCasbin", Method: "POST", Group: "casbin", Desc: "更新Casbin策略"},
	{Path: "/casbin/getPolicyPathByAuthorityId", Method: "POST", Group: "casbin", Desc: "获取角色Casbin策略"},
	{Path: "/api/getApiGroups", Method: "GET", Group: "api", Desc: "获取API分组"},
	{Path: "/api/syncApi", Method: "GET", Group: "api", Desc: "扫描API差异"},
	{Path: "/api/ignoreApi", Method: "POST", Group: "api", Desc: "忽略API"},
	{Path: "/api/enterSyncApi", Method: "POST", Group: "api", Desc: "确认同步API"},
	{Path: "/api/createApi", Method: "POST", Group: "api", Desc: "创建API"},
	{Path: "/api/deleteApi", Method: "POST", Group: "api", Desc: "删除API"},
	{Path: "/api/getApiById", Method: "POST", Group: "api", Desc: "获取API详情"},
	{Path: "/api/updateApi", Method: "POST", Group: "api", Desc: "更新API"},
	{Path: "/api/deleteApisByIds", Method: "DELETE", Group: "api", Desc: "批量删除API"},
	{Path: "/api/setApiRoles", Method: "POST", Group: "api", Desc: "设置API关联角色"},
	{Path: "/api/getAllApis", Method: "POST", Group: "api", Desc: "获取全部API"},
	{Path: "/api/getApiList", Method: "POST", Group: "api", Desc: "分页查询API"},
	{Path: "/api/getApiRoles", Method: "GET", Group: "api", Desc: "获取API关联角色"},
	{Path: "/api/freshCasbin", Method: "GET", Group: "api", Desc: "刷新Casbin缓存"},
	{Path: "/sysOperationRecord/deleteSysOperationRecord", Method: "DELETE", Group: "operationRecord", Desc: "删除操作记录"},
	{Path: "/sysOperationRecord/deleteSysOperationRecordByIds", Method: "DELETE", Group: "operationRecord", Desc: "批量删除操作记录"},
	{Path: "/sysOperationRecord/findSysOperationRecord", Method: "GET", Group: "operationRecord", Desc: "获取操作记录详情"},
	{Path: "/sysOperationRecord/getSysOperationRecordList", Method: "GET", Group: "operationRecord", Desc: "分页查询操作记录"},
	{Path: "/sysLoginLog/deleteLoginLog", Method: "DELETE", Group: "loginLog", Desc: "删除登录日志"},
	{Path: "/sysLoginLog/deleteLoginLogByIds", Method: "DELETE", Group: "loginLog", Desc: "批量删除登录日志"},
	{Path: "/sysLoginLog/findLoginLog", Method: "GET", Group: "loginLog", Desc: "获取登录日志详情"},
	{Path: "/sysLoginLog/getLoginLogList", Method: "GET", Group: "loginLog", Desc: "分页查询登录日志"},
	{Path: "/controller/overview", Method: "GET", Group: "controller", Desc: "获取设备概览", Operator: true, Viewer: true},
	{Path: "/monitor/snapshot", Method: "GET", Group: "monitor", Desc: "获取实时监控快照", Operator: true, Viewer: true},
	{Path: "/monitor/history", Method: "GET", Group: "monitor", Desc: "获取监控历史曲线", Operator: true, Viewer: true},
	{Path: "/monitor/ws", Method: "GET", Group: "monitor", Desc: "实时监控WebSocket", Operator: true, Viewer: true},
}

func writeSecretFileAtomic(dir, name, content string) error {
	tmp, err := os.CreateTemp(dir, name+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(secretFilePerm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, filepath.Join(dir, name)); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func generateRandomPassword(length int) (string, error) {
	out := make([]byte, length)
	maxIdx := big.NewInt(int64(len(initPassAlphabet)))
	for i := range out {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = initPassAlphabet[n.Int64()]
	}
	return string(out), nil
}

func loadOrCreateJWTSecret(dataDir string) (string, error) {
	if err := os.MkdirAll(dataDir, dataDirPerm); err != nil {
		return "", fmt.Errorf("create admin data dir: %w", err)
	}
	if err := os.Chmod(dataDir, dataDirPerm); err != nil {
		return "", fmt.Errorf("chmod admin data dir: %w", err)
	}
	secretPath := filepath.Join(dataDir, jwtSecretFileName)
	if raw, err := os.ReadFile(secretPath); err == nil {
		key := strings.TrimSpace(string(raw))
		if len(key) < jwtSecretHexLen {
			return "", fmt.Errorf("existing jwt secret at %s is too short (%d chars < %d); refusing to overwrite", secretPath, len(key), jwtSecretHexLen)
		}
		if err := os.Chmod(secretPath, secretFilePerm); err != nil {
			return "", fmt.Errorf("chmod jwt secret: %w", err)
		}
		return key, nil
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("read jwt secret: %w", err)
	}

	buf := make([]byte, jwtSecretByteCount)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate jwt secret: %w", err)
	}
	secret := hex.EncodeToString(buf)
	if err := writeSecretFileAtomic(dataDir, jwtSecretFileName, secret+"\n"); err != nil {
		return "", fmt.Errorf("write jwt secret: %w", err)
	}
	return secret, nil
}

func configureGlobals(opts Options, secret string) error {
	global.GVA_CONFIG = config.Server{
		JWT: config.JWT{
			SigningKey:  secret,
			ExpiresTime: defaultJWTExpires,
			BufferTime:  defaultJWTBuffer,
			Issuer:      defaultJWTIssuer,
		},
		System: config.System{
			DbType:       "sqlite",
			RouterPrefix: "/api",
		},
		Captcha: config.Captcha{
			KeyLong:            defaultCaptchaLength,
			ImgWidth:           defaultCaptchaWidth,
			ImgHeight:          defaultCaptchaHeight,
			OpenCaptcha:        defaultOpenCaptchaAttempts,
			OpenCaptchaTimeOut: defaultOpenCaptchaTimeoutSec,
		},
		Sqlite: config.Sqlite{
			GeneralDB: config.GeneralDB{
				Path:         opts.DataDir,
				Dbname:       "admin",
				LogMode:      "warn",
				MaxIdleConns: sqliteMaxIdleConns,
				MaxOpenConns: sqliteMaxOpenConns,
				LogZap:       true,
			},
		},
	}
	return initialize.OtherInit()
}

func seedInitialData(db *gorm.DB, dataDir, username, password string) error {
	var userCount int64
	if err := db.Model(&system.SysUser{}).Count(&userCount).Error; err != nil {
		return fmt.Errorf("count sys_users: %w", err)
	}
	if userCount > 0 {
		return nil
	}

	if strings.TrimSpace(username) == "" {
		username = defaultAdminUser
	}
	var generatedPassword bool
	if strings.TrimSpace(password) == "" {
		var genErr error
		password, genErr = generateRandomPassword(initPasswordLength)
		if genErr != nil {
			return fmt.Errorf("generate initial admin password: %w", genErr)
		}
		generatedPassword = true
	}
	passwordHash, err := utils.BcryptHash(password)
	if err != nil {
		return fmt.Errorf("hash initial admin password: %w", err)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		var rootParent uint
		roles := []system.SysAuthority{
			{AuthorityId: adminRoleID, AuthorityName: "超级管理员", ParentId: &rootParent, DefaultRouter: "dashboard"},
			{AuthorityId: operatorRoleID, AuthorityName: "运维工程师", ParentId: &rootParent, DefaultRouter: "dashboard"},
			{AuthorityId: viewerRoleID, AuthorityName: "只读观察者", ParentId: &rootParent, DefaultRouter: "dashboard"},
		}
		for i := range roles {
			if err := tx.FirstOrCreate(&roles[i], system.SysAuthority{AuthorityId: roles[i].AuthorityId}).Error; err != nil {
				return fmt.Errorf("seed role %d: %w", roles[i].AuthorityId, err)
			}
		}

		// Menus match admin/web/src/view/* component paths 1:1.
		dashboardMenu := system.SysBaseMenu{
			ParentId: 0, Path: "dashboard", Name: "dashboard",
			Component: "view/dashboard/index.vue", Sort: 1,
			Meta: system.Meta{Title: "设备概览", Icon: "odometer"},
		}
		monitorMenu := system.SysBaseMenu{
			ParentId: 0, Path: "monitor", Name: "monitor",
			Component: "view/monitor/index.vue", Sort: 2,
			Meta: system.Meta{Title: "实时监控", Icon: "monitor"},
		}
		superAdminMenu := system.SysBaseMenu{
			ParentId: 0, Path: "admin", Name: "superAdmin",
			Component: "view/superAdmin/index.vue", Sort: 3,
			Meta: system.Meta{Title: "系统管理", Icon: "setting"},
		}
		personMenu := system.SysBaseMenu{
			ParentId: 0, Path: "person", Name: "person",
			Component: "view/person/person.vue", Hidden: true, Sort: 4,
			Meta: system.Meta{Title: "个人信息", Icon: "user"},
		}
		for _, m := range []*system.SysBaseMenu{&dashboardMenu, &monitorMenu, &superAdminMenu, &personMenu} {
			if err := tx.Create(m).Error; err != nil {
				return fmt.Errorf("seed top menu %s: %w", m.Name, err)
			}
		}

		subMenus := []*system.SysBaseMenu{
			{ParentId: superAdminMenu.ID, Path: "user", Name: "user", Component: "view/superAdmin/user/user.vue", Sort: 1, Meta: system.Meta{Title: "用户管理", Icon: "user"}},
			{ParentId: superAdminMenu.ID, Path: "authority", Name: "authority", Component: "view/superAdmin/authority/authority.vue", Sort: 2, Meta: system.Meta{Title: "角色管理", Icon: "avatar"}},
			{ParentId: superAdminMenu.ID, Path: "menu", Name: "menu", Component: "view/superAdmin/menu/menu.vue", Sort: 3, Meta: system.Meta{Title: "菜单管理", Icon: "tickets"}},
			{ParentId: superAdminMenu.ID, Path: "operation", Name: "operation", Component: "view/superAdmin/operation/sysOperationRecord.vue", Sort: 4, Meta: system.Meta{Title: "操作日志", Icon: "list"}},
			{ParentId: superAdminMenu.ID, Path: "loginLog", Name: "loginLog", Component: "view/superAdmin/loginLog/loginLog.vue", Sort: 5, Meta: system.Meta{Title: "登录日志", Icon: "document"}},
		}
		for _, m := range subMenus {
			if err := tx.Create(m).Error; err != nil {
				return fmt.Errorf("seed sub menu %s: %w", m.Name, err)
			}
		}

		allMenus := append([]system.SysBaseMenu{dashboardMenu, monitorMenu, superAdminMenu, personMenu}, derefMenus(subMenus)...)
		if err := linkRoleMenus(tx, adminRoleID, allMenus); err != nil {
			return err
		}
		viewMenus := []system.SysBaseMenu{dashboardMenu, monitorMenu, personMenu}
		if err := linkRoleMenus(tx, operatorRoleID, viewMenus); err != nil {
			return err
		}
		if err := linkRoleMenus(tx, viewerRoleID, viewMenus); err != nil {
			return err
		}

		apis := make([]system.SysApi, 0, len(systemAPISeeds))
		var rules []gormadapter.CasbinRule
		for _, s := range systemAPISeeds {
			apis = append(apis, system.SysApi{
				Path:        s.Path,
				Method:      s.Method,
				ApiGroup:    s.Group,
				Description: s.Desc,
			})
			rules = append(rules, gormadapter.CasbinRule{Ptype: "p", V0: strconv.Itoa(int(adminRoleID)), V1: s.Path, V2: s.Method})
			if s.Operator {
				rules = append(rules, gormadapter.CasbinRule{Ptype: "p", V0: strconv.Itoa(int(operatorRoleID)), V1: s.Path, V2: s.Method})
			}
			if s.Viewer {
				rules = append(rules, gormadapter.CasbinRule{Ptype: "p", V0: strconv.Itoa(int(viewerRoleID)), V1: s.Path, V2: s.Method})
			}
		}
		if err := tx.Create(&apis).Error; err != nil {
			return fmt.Errorf("seed apis: %w", err)
		}
		if err := tx.Create(&rules).Error; err != nil {
			return fmt.Errorf("seed casbin rules: %w", err)
		}

		adminUser := system.SysUser{
			UUID:        uuid.New(),
			Username:    username,
			Password:    passwordHash,
			NickName:    "Administrator",
			AuthorityId: adminRoleID,
			Enable:      system.UserEnableActive,
		}
		if err := tx.Create(&adminUser).Error; err != nil {
			return fmt.Errorf("seed admin user: %w", err)
		}
		if err := tx.Create(&system.SysUserAuthority{
			SysUserId:               adminUser.ID,
			SysAuthorityAuthorityId: adminRoleID,
		}).Error; err != nil {
			return fmt.Errorf("seed admin user authority: %w", err)
		}
		if generatedPassword {
			if err := writeSecretFileAtomic(dataDir, initPasswordFile, password+"\n"); err != nil {
				return fmt.Errorf("write initial admin password file: %w", err)
			}
			if global.GVA_LOG != nil {
				global.GVA_LOG.Info("generated initial admin credentials; change password after first login",
					zap.String("username", username),
					zap.String("password_file", filepath.Join(dataDir, initPasswordFile)),
				)
			}
		}
		return nil
	})
}

func derefMenus(ptrs []*system.SysBaseMenu) []system.SysBaseMenu {
	out := make([]system.SysBaseMenu, len(ptrs))
	for i, p := range ptrs {
		out[i] = *p
	}
	return out
}

func linkRoleMenus(tx *gorm.DB, roleID uint, menus []system.SysBaseMenu) error {
	roleStr := strconv.Itoa(int(roleID))
	rows := make([]system.SysAuthorityMenu, 0, len(menus))
	for _, m := range menus {
		rows = append(rows, system.SysAuthorityMenu{
			MenuId:      strconv.Itoa(int(m.ID)),
			AuthorityId: roleStr,
		})
	}
	if err := tx.Create(&rows).Error; err != nil {
		return fmt.Errorf("link role %d menus: %w", roleID, err)
	}
	return nil
}

func ensureMonitorCasbinPolicies(db *gorm.DB) error {
	var existingCount int64
	if err := db.Model(&system.SysApi{}).Where("api_group IN ?", []string{"controller", "monitor"}).Count(&existingCount).Error; err != nil {
		return err
	}
	if existingCount > 0 {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, s := range systemAPISeeds {
			if s.Group != "controller" && s.Group != "monitor" {
				continue
			}
			var apiRow system.SysApi
			if err := tx.Where("path = ? AND method = ?", s.Path, s.Method).FirstOrCreate(&apiRow, system.SysApi{
				Path:        s.Path,
				Method:      s.Method,
				ApiGroup:    s.Group,
				Description: s.Desc,
			}).Error; err != nil {
				return err
			}
			roleIDs := []uint{adminRoleID}
			if s.Operator {
				roleIDs = append(roleIDs, operatorRoleID)
			}
			if s.Viewer {
				roleIDs = append(roleIDs, viewerRoleID)
			}
			for _, rid := range roleIDs {
				rule := gormadapter.CasbinRule{
					Ptype: "p",
					V0:    strconv.Itoa(int(rid)),
					V1:    s.Path,
					V2:    s.Method,
				}
				var count int64
				if err := tx.Model(&gormadapter.CasbinRule{}).
					Where("ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", rule.Ptype, rule.V0, rule.V1, rule.V2).
					Count(&count).Error; err != nil {
					return err
				}
				if count == 0 {
					if err := tx.Create(&rule).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

func bootstrapSystem(opts Options) (*gorm.DB, error) {
	if opts.DataDir == "" {
		return nil, fmt.Errorf("admin: DataDir is required")
	}
	if opts.Logger != nil {
		global.GVA_LOG = opts.Logger
	}
	secret, err := loadOrCreateJWTSecret(opts.DataDir)
	if err != nil {
		return nil, err
	}
	if err := configureGlobals(opts, secret); err != nil {
		return nil, err
	}
	db, err := initialize.Gorm()
	if err != nil {
		return nil, err
	}
	cleanupOnErr := func() {
		if global.BlackCache != nil {
			global.BlackCache.Stop()
		}
		utils.ResetCasbin()
		if sqlDB, dbErr := db.DB(); dbErr == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
		global.GVA_DB = nil
	}
	global.GVA_DB = db

	if err := initialize.RegisterTables(db); err != nil {
		cleanupOnErr()
		return nil, fmt.Errorf("migrate admin tables: %w", err)
	}
	if err := db.AutoMigrate(&gormadapter.CasbinRule{}); err != nil {
		cleanupOnErr()
		return nil, fmt.Errorf("migrate casbin_rule table: %w", err)
	}
	if err := seedInitialData(db, opts.DataDir, opts.InitUsername, opts.InitPassword); err != nil {
		cleanupOnErr()
		return nil, err
	}
	if err := ensureMonitorCasbinPolicies(db); err != nil {
		cleanupOnErr()
		return nil, err
	}
	if err := utils.InitCasbin(db); err != nil {
		cleanupOnErr()
		return nil, err
	}
	if err := systemSvc.LoadAll(); err != nil {
		cleanupOnErr()
		return nil, err
	}
	return db, nil
}
