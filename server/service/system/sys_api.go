package system

import (
	"errors"
	"fmt"
	"path"
	"strings"

	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/ethermeta-org/ultimateAdmin/server/global"
	"github.com/ethermeta-org/ultimateAdmin/server/model/common/request"
	"github.com/ethermeta-org/ultimateAdmin/server/model/system"
	systemRes "github.com/ethermeta-org/ultimateAdmin/server/model/system/response"
	"github.com/ethermeta-org/ultimateAdmin/server/utils"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: CreateApi
//@description: 新增基础api
//@param: api model.SysApi
//@return: err error

type ApiService struct{}

var ApiServiceApp = new(ApiService)

func (apiService *ApiService) CreateApi(api system.SysApi) (err error) {
	if !errors.Is(global.GVA_DB.Where("path = ? AND method = ?", api.Path, api.Method).First(&system.SysApi{}).Error, gorm.ErrRecordNotFound) {
		return errors.New("存在相同api")
	}
	return global.GVA_DB.Create(&api).Error
}

func (apiService *ApiService) GetApiGroups() (groups []string, groupApiMap map[string]string, err error) {
	var apis []system.SysApi
	err = global.GVA_DB.Find(&apis).Error
	if err != nil {
		return
	}
	groupApiMap = make(map[string]string, 0)
	for i := range apis {
		pathArr := strings.Split(apis[i].Path, "/")
		newGroup := true
		for i2 := range groups {
			if groups[i2] == apis[i].ApiGroup {
				newGroup = false
			}
		}
		if newGroup {
			groups = append(groups, apis[i].ApiGroup)
		}
		if len(pathArr) > 1 && pathArr[1] != "" {
			groupApiMap[pathArr[1]] = apis[i].ApiGroup
		}
	}
	return
}

func (apiService *ApiService) SyncApi() (newApis, deleteApis, ignoreApis []system.SysApi, err error) {
	newApis = make([]system.SysApi, 0)
	deleteApis = make([]system.SysApi, 0)
	ignoreApis = make([]system.SysApi, 0)
	var apis []system.SysApi
	err = global.GVA_DB.Find(&apis).Error
	if err != nil {
		return
	}
	var ignores []system.SysIgnoreApi
	err = global.GVA_DB.Find(&ignores).Error
	if err != nil {
		return
	}

	for i := range ignores {
		ignoreApis = append(ignoreApis, system.SysApi{
			Path:        ignores[i].Path,
			Description: "",
			ApiGroup:    "",
			Method:      ignores[i].Method,
		})
	}

	cleanPrefix := ""
	if global.GVA_CONFIG.System.RouterPrefix != "" {
		cleanPrefix = path.Clean("/" + strings.TrimPrefix(global.GVA_CONFIG.System.RouterPrefix, "/"))
	}

	var cacheApis []system.SysApi
	for i := range global.GVA_ROUTERS {
		rawPath := path.Clean("/" + strings.TrimPrefix(global.GVA_ROUTERS[i].Path, "/"))
		if cleanPrefix != "" && cleanPrefix != "/" {
			if !strings.HasPrefix(rawPath, cleanPrefix+"/") {
				continue
			}
			rawPath = strings.TrimPrefix(rawPath, cleanPrefix)
		}
		if rawPath == "/health" || rawPath == "" || rawPath == "/" {
			continue
		}
		ignoresFlag := false
		for j := range ignores {
			if ignores[j].Path == rawPath && ignores[j].Method == global.GVA_ROUTERS[i].Method {
				ignoresFlag = true
				break
			}
		}
		if !ignoresFlag {
			cacheApis = append(cacheApis, system.SysApi{
				Path:   rawPath,
				Method: global.GVA_ROUTERS[i].Method,
			})
		}
	}

	//对比数据库中的api和内存中的api，如果数据库中的api不存在于内存中，则把api放入删除数组，如果内存中的api不存在于数据库中，则把api放入新增数组
	for i := range cacheApis {
		var flag bool
		// 如果存在于内存不存在于api数组中
		for j := range apis {
			if cacheApis[i].Path == apis[j].Path && cacheApis[i].Method == apis[j].Method {
				flag = true
			}
		}
		if !flag {
			newApis = append(newApis, system.SysApi{
				Path:        cacheApis[i].Path,
				Description: "",
				ApiGroup:    "",
				Method:      cacheApis[i].Method,
			})
		}
	}

	for i := range apis {
		var flag bool
		// 如果存在于api数组不存在于内存
		for j := range cacheApis {
			if cacheApis[j].Path == apis[i].Path && cacheApis[j].Method == apis[i].Method {
				flag = true
			}
		}
		if !flag {
			deleteApis = append(deleteApis, apis[i])
		}
	}
	return
}

func (apiService *ApiService) IgnoreApi(ignoreApi system.SysIgnoreApi) (err error) {
	if ignoreApi.Flag {
		return global.GVA_DB.Create(&ignoreApi).Error
	}
	return global.GVA_DB.Unscoped().Delete(&ignoreApi, "path = ? AND method = ?", ignoreApi.Path, ignoreApi.Method).Error
}

func deleteCasbinRuleOnTx(tx *gorm.DB, apiPath, method string) error {
	return tx.Where("ptype = 'p' AND v1 = ? AND v2 = ?", apiPath, method).
		Delete(&gormadapter.CasbinRule{}).Error
}

func (apiService *ApiService) EnterSyncApi(syncApis systemRes.SysSyncApis) error {
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if len(syncApis.NewApis) > 0 {
			if txErr := tx.Create(&syncApis.NewApis).Error; txErr != nil {
				return txErr
			}
		}
		for i := range syncApis.DeleteApis {
			if txErr := deleteCasbinRuleOnTx(tx, syncApis.DeleteApis[i].Path, syncApis.DeleteApis[i].Method); txErr != nil {
				return txErr
			}
			if txErr := tx.Delete(&system.SysApi{}, "path = ? AND method = ?", syncApis.DeleteApis[i].Path, syncApis.DeleteApis[i].Method).Error; txErr != nil {
				return txErr
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return CasbinServiceApp.FreshCasbin()
}

func (apiService *ApiService) DeleteApi(api system.SysApi) error {
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var entity system.SysApi
		if err := tx.First(&entity, "id = ?", api.ID).Error; err != nil {
			return err
		}
		if err := tx.Delete(&entity).Error; err != nil {
			return err
		}
		return deleteCasbinRuleOnTx(tx, entity.Path, entity.Method)
	})
	if err != nil {
		return err
	}
	return CasbinServiceApp.FreshCasbin()
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAPIInfoList
//@description: 分页获取数据,
//@param: api model.SysApi, info request.PageInfo, order string, desc bool
//@return: list interface{}, total int64, err error

func (apiService *ApiService) GetAPIInfoList(api system.SysApi, info request.PageInfo, order string, desc bool) (list interface{}, total int64, err error) {
	page, pageSize := utils.ClampPageInfo(info.Page, info.PageSize)
	limit := pageSize
	offset := pageSize * (page - 1)
	db := global.GVA_DB.Model(&system.SysApi{})
	var apiList []system.SysApi

	if api.Path != "" {
		db = db.Where("path LIKE ?", "%"+api.Path+"%")
	}

	if api.Description != "" {
		db = db.Where("description LIKE ?", "%"+api.Description+"%")
	}

	if api.Method != "" {
		db = db.Where("method = ?", api.Method)
	}

	if api.ApiGroup != "" {
		db = db.Where("api_group = ?", api.ApiGroup)
	}

	err = db.Count(&total).Error

	if err != nil {
		return apiList, total, err
	}

	db = db.Limit(limit).Offset(offset)
	OrderStr := "id desc"
	if order != "" {
		orderMap := make(map[string]bool, 5)
		orderMap["id"] = true
		orderMap["path"] = true
		orderMap["api_group"] = true
		orderMap["description"] = true
		orderMap["method"] = true
		if !orderMap[order] {
			err = fmt.Errorf("非法的排序字段: %v", order)
			return apiList, total, err
		}
		OrderStr = order
		if desc {
			OrderStr = order + " desc"
		}
	}
	err = db.Order(OrderStr).Find(&apiList).Error
	return apiList, total, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetAllApis
//@description: 获取所有的api
//@return:  apis []model.SysApi, err error

func (apiService *ApiService) GetAllApis(authorityID uint) (apis []system.SysApi, err error) {
	parentAuthorityID, err := AuthorityServiceApp.GetParentAuthorityID(authorityID)
	if err != nil {
		return nil, err
	}
	err = global.GVA_DB.Order("id desc").Find(&apis).Error
	if parentAuthorityID == 0 || !global.GVA_CONFIG.System.UseStrictAuth {
		return
	}
	paths := CasbinServiceApp.GetPolicyPathByAuthorityId(authorityID)
	// 挑选 apis里面的path和method也在paths里面的api
	var authApis []system.SysApi
	for i := range apis {
		for j := range paths {
			if paths[j].Path == apis[i].Path && paths[j].Method == apis[i].Method {
				authApis = append(authApis, apis[i])
			}
		}
	}
	return authApis, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetApiById
//@description: 根据id获取api
//@param: id float64
//@return: api model.SysApi, err error

func (apiService *ApiService) GetApiById(id int) (api system.SysApi, err error) {
	err = global.GVA_DB.First(&api, "id = ?", id).Error
	return
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateApi
//@description: 根据id更新api
//@param: api model.SysApi
//@return: err error

func (apiService *ApiService) UpdateApi(api system.SysApi) (err error) {
	var oldA system.SysApi
	if err = global.GVA_DB.First(&oldA, "id = ?", api.ID).Error; err != nil {
		return err
	}
	pathChanged := oldA.Path != api.Path || oldA.Method != api.Method
	if pathChanged {
		var duplicateApi system.SysApi
		if ferr := global.GVA_DB.First(&duplicateApi, "path = ? AND method = ?", api.Path, api.Method).Error; ferr != nil {
			if !errors.Is(ferr, gorm.ErrRecordNotFound) {
				return ferr
			}
		} else if duplicateApi.ID != api.ID {
			return errors.New("存在相同api路径")
		}
	}

	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if pathChanged {
			if txErr := tx.Model(&gormadapter.CasbinRule{}).
				Where("ptype = 'p' AND v1 = ? AND v2 = ?", oldA.Path, oldA.Method).
				Updates(map[string]interface{}{
					"v1": api.Path,
					"v2": api.Method,
				}).Error; txErr != nil {
				return txErr
			}
		}
		return tx.Save(&api).Error
	})
	if err != nil {
		return err
	}
	if pathChanged {
		return CasbinServiceApp.FreshCasbin()
	}
	return nil
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteApisByIds
//@description: 删除选中API
//@param: apis []model.SysApi
//@return: err error

func (apiService *ApiService) DeleteApisByIds(ids request.IdsReq) error {
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var apis []system.SysApi
		if err := tx.Find(&apis, "id in ?", ids.Ids).Error; err != nil {
			return err
		}
		if err := tx.Delete(&[]system.SysApi{}, "id in ?", ids.Ids).Error; err != nil {
			return err
		}
		for _, sysApi := range apis {
			if err := deleteCasbinRuleOnTx(tx, sysApi.Path, sysApi.Method); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return CasbinServiceApp.FreshCasbin()
}
