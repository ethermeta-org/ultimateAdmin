<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="菜单管理"
      header-subtitle="配置动态菜单树、组件路径、图标、路由参数与按钮权限"
    >
      <IxButton variant="primary" icon="add-circle" @click="addMenu(0)">
        新增根菜单
      </IxButton>
    </IxContentHeader>

    <div class="uc-table-box">
      <IxDataTable
        :columns="columns"
        :rows="tableData"
        row-key="ID"
        tree-children-key="children"
        :default-expand-all="true"
        empty-text="暂无菜单"
      >
        <template #cell-title="{ row }">
          <span>{{ row.meta?.title || row.name }}</span>
        </template>
        <template #cell-icon="{ row }">
          <div v-if="row.meta?.icon" class="inline-flex items-center gap-1.5">
            <IxIcon :name="resolveIxIcon(row.meta.icon)" size="16" />
            <span class="text-xs font-mono text-[var(--si-sys-color-text-secondary)]">
              {{ row.meta.icon }}
            </span>
          </div>
          <span v-else>-</span>
        </template>
        <template #cell-hidden="{ row }">
          <IxPill :variant="row.hidden ? 'warning' : 'success'">
            {{ row.hidden ? '隐藏' : '显示' }}
          </IxPill>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-wrap items-center gap-1">
            <IxButton variant="subtle-tertiary" icon="add-circle" @click="addMenu(row.ID)">
              添加子菜单
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="pen" @click="editMenu(row.ID)">
              编辑
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="user" @click="openAssignRoleDrawer(row)">
              分配角色
            </IxButton>
            <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteMenu(row.ID)">
              删除
            </IxButton>
          </div>
        </template>
      </IxDataTable>
    </div>

    <!-- 新增 / 编辑菜单抽屉 -->
    <IxSideDrawer
      v-model="dialogFormVisible"
      :title="dialogTitle"
      @close="initForm"
    >
      <div class="flex flex-col gap-5">
        <WarningBar title="新增菜单，需要在角色管理内配置权限才可使用" />

        <div class="uc-surface flex flex-col gap-3">
          <div class="font-semibold text-sm">基础信息</div>
          <div class="uc-field">
            <label class="uc-field-label uc-required">文件路径</label>
            <components-cascader :component="form.component" @change="fmtComponent" />
            <div v-if="formErrors.component" class="text-xs text-[var(--si-sys-color-text-danger)]">
              {{ formErrors.component }}
            </div>
            <div class="flex items-center gap-2 text-xs text-[var(--si-sys-color-text-secondary)]">
              <IxIcon name="info" size="16" />
              <span>如果菜单包含子菜单，可点击使用通用容器：</span>
              <IxButton variant="subtle-tertiary" @click="setRouterHolder">
                设为 RouterHolder
              </IxButton>
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <IxInput
              v-model="form.meta.title"
              label="展示名称"
              placeholder="请输入菜单展示名称"
              :class="{ 'ix-invalid': Boolean(formErrors.title) }"
              :invalid-text="formErrors.title"
              @valueChange="formErrors.title = ''"
            />
            <IxInput
              v-model="form.name"
              label="路由 Name"
              placeholder="唯一英文字符串"
              :class="{ 'ix-invalid': Boolean(formErrors.name) }"
              :invalid-text="formErrors.name"
              @valueChange="changeName"
            />
          </div>
        </div>

        <div class="uc-surface flex flex-col gap-3">
          <div class="font-semibold text-sm">路由与显示配置</div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div class="uc-field">
              <label class="uc-field-label">父节点</label>
              <select
                class="uc-select w-full"
                aria-label="父节点"
                :disabled="!isEdit"
                :value="form.parentId"
                @change="form.parentId = Number($event.target.value)"
              >
                <option
                  v-for="opt in flatMenuOptions"
                  :key="opt.ID"
                  :value="opt.ID"
                  :disabled="opt.disabled"
                >
                  {{ `${'　'.repeat(opt.depth)}${opt.title}` }}
                </option>
              </select>
            </div>

            <div class="uc-field">
              <div class="flex items-center justify-between">
                <label class="uc-field-label uc-required">路由 Path</label>
                <IxCheckbox v-model="checkFlag" label="自定义后缀参数" />
              </div>
              <IxInput
                v-model="form.path"
                :disabled="!checkFlag"
                placeholder="建议只在后方拼接参数"
                :class="{ 'ix-invalid': Boolean(formErrors.path) }"
                :invalid-text="formErrors.path"
                @valueChange="formErrors.path = ''"
              />
            </div>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
            <div class="uc-field md:col-span-2">
              <label class="uc-field-label">图标</label>
              <IconPicker v-model="form.meta.icon" />
            </div>
            <IxNumberInput
              v-model="form.sort"
              label="排序标记"
              placeholder="数字"
              :min="0"
              :class="{ 'ix-invalid': Boolean(formErrors.sort) }"
              :invalid-text="formErrors.sort"
              @valueChange="formErrors.sort = ''"
            />
          </div>
        </div>

        <div class="uc-surface flex flex-col gap-3">
          <div class="font-semibold text-sm">高级配置</div>
          <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
            <IxInput
              v-model="form.meta.activeName"
              label="高亮菜单 (activeName)"
              :placeholder="form.name || '默认为当前路由 Name'"
            />

            <div class="uc-field">
              <label class="uc-field-label">是否隐藏</label>
              <select
                class="uc-select w-full"
                :value="String(Boolean(form.hidden))"
                @change="form.hidden = $event.target.value === 'true'"
              >
                <option value="false">显示</option>
                <option value="true">隐藏</option>
              </select>
            </div>

            <div class="uc-field">
              <label class="uc-field-label">KeepAlive 缓存</label>
              <select
                class="uc-select w-full"
                :value="String(Boolean(form.meta.keepAlive))"
                @change="form.meta.keepAlive = $event.target.value === 'true'"
              >
                <option value="false">否</option>
                <option value="true">是</option>
              </select>
            </div>

            <div class="uc-field">
              <label class="uc-field-label">CloseTab</label>
              <select
                class="uc-select w-full"
                :value="String(Boolean(form.meta.closeTab))"
                @change="form.meta.closeTab = $event.target.value === 'true'"
              >
                <option value="false">否</option>
                <option value="true">是</option>
              </select>
            </div>

            <div class="uc-field">
              <label class="uc-field-label">是否为基础页面</label>
              <select
                class="uc-select w-full"
                :value="String(Boolean(form.meta.defaultMenu))"
                @change="form.meta.defaultMenu = $event.target.value === 'true'"
              >
                <option value="false">否</option>
                <option value="true">是</option>
              </select>
            </div>

            <div class="uc-field">
              <label class="uc-field-label">路由动画</label>
              <select
                class="uc-select w-full"
                :value="form.meta.transitionType || ''"
                @change="form.meta.transitionType = $event.target.value"
              >
                <option value="">跟随全局</option>
                <option value="fade">淡入淡出</option>
                <option value="slide">滑动</option>
                <option value="zoom">缩放</option>
                <option value="none">无动画</option>
              </select>
            </div>
          </div>
        </div>

        <!-- 菜单参数配置 -->
        <div class="uc-surface flex flex-col gap-3">
          <div class="flex items-center justify-between">
            <span class="font-semibold text-sm">菜单参数配置</span>
            <IxButton variant="secondary" icon="plus" @click="addParameter(form)">
              新增参数
            </IxButton>
          </div>
          <IxDataTable
            :columns="paramColumns"
            :rows="form.parameters || []"
            :row-key="getChildRowKey"
            empty-text="暂无路由参数"
          >
            <template #cell-type="{ row }">
              <select v-model="row.type" class="uc-select w-full">
                <option value="query">query</option>
                <option value="params">params</option>
              </select>
            </template>
            <template #cell-key="{ row }">
              <IxInput v-model="row.key" placeholder="参数 key" />
            </template>
            <template #cell-value="{ row }">
              <IxInput v-model="row.value" placeholder="参数值" />
            </template>
            <template #cell-actions="{ index }">
              <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteParameter(form.parameters, index)">
                删除
              </IxButton>
            </template>
          </IxDataTable>
        </div>

        <!-- 可控按钮配置 -->
        <div class="uc-surface flex flex-col gap-3">
          <div class="flex items-center justify-between">
            <span class="font-semibold text-sm">可控按钮配置</span>
            <IxButton variant="secondary" icon="plus" @click="addBtn(form)">
              新增按钮
            </IxButton>
          </div>
          <IxDataTable
            :columns="btnColumns"
            :rows="form.menuBtn || []"
            :row-key="getChildRowKey"
            empty-text="暂无可控按钮"
          >
            <template #cell-name="{ row }">
              <IxInput v-model="row.name" placeholder="按钮标识" />
            </template>
            <template #cell-desc="{ row }">
              <IxInput v-model="row.desc" placeholder="按钮备注" />
            </template>
            <template #cell-actions="{ index }">
              <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteBtn(form.menuBtn, index)">
                删除
              </IxButton>
            </template>
          </IxDataTable>
        </div>
      </div>

      <template #footer>
        <IxButton variant="secondary" @click="closeDialog">取消</IxButton>
        <IxButton variant="primary" @click="enterDialog">确定</IxButton>
      </template>
    </IxSideDrawer>

    <!-- 分配给角色抽屉 -->
    <IxSideDrawer
      v-model="assignRoleDrawerVisible"
      :title="`分配角色 - ${assignMenuRow.meta?.title || assignMenuRow.name || ''}`"
      width="500px"
    >
      <div class="flex flex-col gap-3">
        <WarningBar title="注：保存时将全量覆盖该菜单的角色关联关系；作为角色首页的菜单不可取消勾选" />
        <IxCheckTree
          :nodes="authorityTreeData"
          :model-value="selectedRoleIds"
          id-key="authorityId"
          label-key="authorityName"
          :check-strictly="true"
          empty-text="暂无角色"
          @update:modelValue="onRoleSelectionChange"
        >
          <template #node-extra="{ node }">
            <IxPill v-if="defaultRouterAuthorityIds.has(node.authorityId)" variant="accent">
              该角色默认首页
            </IxPill>
          </template>
        </IxCheckTree>
      </div>
      <template #footer>
        <IxButton variant="secondary" @click="assignRoleDrawerVisible = false">取消</IxButton>
        <IxButton variant="primary" :loading="assignRoleSubmitting" @click="confirmAssignRole">
          确定
        </IxButton>
      </template>
    </IxSideDrawer>
  </div>
</template>

<script setup>
  import { computed, reactive, ref } from 'vue'
  import {
    IxButton,
    IxCheckbox,
    IxContentHeader,
    IxIcon,
    IxInput,
    IxNumberInput,
    IxPill
  } from '@siemens/ix-vue'
  import {
    addBaseMenu,
    deleteBaseMenu,
    getBaseMenuById,
    getMenuList,
    getMenuRoles,
    setMenuRoles,
    updateBaseMenu
  } from '@/api/menu'
  import { getAuthorityList } from '@/api/authority'
  import { canRemoveAuthorityBtnApi } from '@/api/authorityBtn'
  import IconPicker from '@/view/superAdmin/menu/icon.vue'
  import ComponentsCascader from '@/view/superAdmin/menu/components/components-cascader.vue'
  import WarningBar from '@/components/warningBar/warningBar.vue'
  import IxCheckTree from '@/components/ix/IxCheckTree.vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import IxSideDrawer from '@/components/ix/IxSideDrawer.vue'
  import pathInfo from '@/pathInfo.json'
  import { resolveIxIcon } from '@/utils/ixIcons'
  import {
    confirmAction,
    toastError,
    toastInfo,
    toastSuccess,
    toastWarning
  } from '@/utils/ixFeedback'
  import { toLowerCase } from '@/utils/stringFun'

  defineOptions({
    name: 'Menus'
  })

  const columns = [
    { key: 'ID', label: 'ID', width: '90px' },
    { key: 'title', label: '展示名称', minWidth: '130px' },
    { key: 'icon', label: '图标', minWidth: '140px' },
    { key: 'name', label: '路由 Name', minWidth: '140px' },
    { key: 'path', label: '路由 Path', minWidth: '140px' },
    { key: 'hidden', label: '状态', width: '84px' },
    { key: 'parentId', label: '父节点', width: '84px' },
    { key: 'sort', label: '排序', width: '72px' },
    { key: 'component', label: '文件路径', minWidth: '240px' },
    { key: 'actions', label: '操作', width: '320px' }
  ]

  const paramColumns = [
    { key: 'type', label: '类型', width: '120px' },
    { key: 'key', label: '参数 key', minWidth: '130px' },
    { key: 'value', label: '参数值', minWidth: '130px' },
    { key: 'actions', label: '操作', width: '90px' }
  ]

  const btnColumns = [
    { key: 'name', label: '按钮名称', minWidth: '140px' },
    { key: 'desc', label: '备注', minWidth: '160px' },
    { key: 'actions', label: '操作', width: '90px' }
  ]

  const emptyForm = () => ({
    ID: 0,
    path: '',
    name: '',
    hidden: false,
    parentId: 0,
    sort: 0,
    component: '',
    meta: {
      activeName: '',
      title: '',
      icon: '',
      defaultMenu: false,
      closeTab: false,
      keepAlive: false,
      transitionType: ''
    },
    parameters: [],
    menuBtn: []
  })

  let childRowSeq = 0
  const childRowKeys = new WeakMap()
  const getChildRowKey = (row) => {
    if (row?.ID) return `id:${row.ID}`
    let uid = childRowKeys.get(row)
    if (!uid) {
      uid = `tmp:${++childRowSeq}`
      childRowKeys.set(row, uid)
    }
    return uid
  }

  const tableData = ref([])
  const form = ref(emptyForm())
  const formErrors = reactive({
    name: '',
    path: '',
    component: '',
    title: '',
    sort: ''
  })
  const checkFlag = ref(false)
  const dialogFormVisible = ref(false)
  const isEdit = ref(false)
  const dialogTitle = ref('新增菜单')

  const getTableData = async () => {
    const table = await getMenuList()
    if (table.code === 0) {
      tableData.value = table.data || []
    }
  }
  getTableData()

  const flatMenuOptions = computed(() => {
    const list = [{ ID: 0, title: '根目录', disabled: false, depth: 0 }]
    const walk = (nodes, depth, parentDisabled) => {
      nodes?.forEach((item) => {
        const disabled = parentDisabled || item.ID === form.value.ID
        list.push({
          ID: item.ID,
          title: item?.meta?.title || item.name || String(item.ID),
          disabled,
          depth
        })
        if (item.children?.length) {
          walk(item.children, depth + 1, disabled)
        }
      })
    }
    walk(tableData.value, 1, false)
    return list
  })

  const setRouterHolder = () => {
    form.value.component = 'view/routerHolder.vue'
    formErrors.component = ''
  }

  const fmtComponent = (component) => {
    const clean = String(component || '').replace(/\\/g, '/')
    form.value.component = clean
    formErrors.component = ''
    const resolvedName = pathInfo[`/src/${clean}`]
    if (resolvedName) {
      form.value.name = toLowerCase(resolvedName)
      formErrors.name = ''
      if (!isEdit.value && !checkFlag.value) {
        form.value.path = form.value.name
        formErrors.path = ''
      }
    }
  }

  const changeName = () => {
    formErrors.name = ''
    if (!isEdit.value && !checkFlag.value) {
      form.value.path = form.value.name
      formErrors.path = ''
    }
  }

  const addParameter = (target) => {
    if (!target.parameters) target.parameters = []
    target.parameters.push({ type: 'query', key: '', value: '' })
  }

  const deleteParameter = (parameters, index) => {
    parameters.splice(index, 1)
  }

  const addBtn = (target) => {
    if (!target.menuBtn) target.menuBtn = []
    target.menuBtn.push({ name: '', desc: '' })
  }

  const deleteBtn = async (btns, index) => {
    const btn = btns[index]
    if (!btn?.ID) {
      btns.splice(index, 1)
      return
    }
    const res = await canRemoveAuthorityBtnApi({ id: btn.ID })
    if (res.code === 0) {
      btns.splice(index, 1)
    }
  }

  const initForm = () => {
    checkFlag.value = false
    formErrors.name = ''
    formErrors.path = ''
    formErrors.component = ''
    formErrors.title = ''
    formErrors.sort = ''
    form.value = emptyForm()
  }

  const closeDialog = () => {
    dialogFormVisible.value = false
    initForm()
  }

  const addMenu = (id) => {
    initForm()
    dialogTitle.value = '新增菜单'
    form.value.parentId = Number(id) || 0
    isEdit.value = false
    dialogFormVisible.value = true
  }

  const editMenu = async (id) => {
    initForm()
    dialogTitle.value = '编辑菜单'
    const res = await getBaseMenuById({ id })
    if (res.code === 0 && res.data?.menu) {
      const m = res.data.menu
      form.value = {
        ...emptyForm(),
        ...m,
        meta: {
          ...emptyForm().meta,
          ...(m.meta || {})
        },
        parameters: m.parameters || [],
        menuBtn: m.menuBtn || []
      }
      isEdit.value = true
      dialogFormVisible.value = true
    }
  }

  const validateMenuForm = () => {
    formErrors.name = ''
    formErrors.path = ''
    formErrors.component = ''
    formErrors.title = ''
    formErrors.sort = ''
    if (!String(form.value.component || '').trim()) {
      formErrors.component = '请输入文件路径'
    }
    if (!String(form.value.meta?.title || '').trim()) {
      formErrors.title = '请输入菜单展示名称'
    }
    if (!String(form.value.name || '').trim()) {
      formErrors.name = '请输入路由 Name'
    }
    if (!String(form.value.path || '').trim()) {
      formErrors.path = '请输入菜单 Path'
    }
    const sortNum = Number(form.value.sort)
    if (form.value.sort === '' || !Number.isFinite(sortNum) || sortNum < 0) {
      formErrors.sort = '排序标记需为大于等于 0 的数字'
    }
    return (
      !formErrors.name &&
      !formErrors.path &&
      !formErrors.component &&
      !formErrors.title &&
      !formErrors.sort
    )
  }

  const enterDialog = async () => {
    if (!validateMenuForm()) return
    const payload = {
      ...form.value,
      sort: Number(form.value.sort) || 0
    }
    const res = isEdit.value
      ? await updateBaseMenu(payload)
      : await addBaseMenu(payload)
    if (res.code === 0) {
      toastSuccess(
        isEdit.value ? '编辑成功' : '添加成功，请到角色管理页面分配权限'
      )
      await getTableData()
      closeDialog()
    }
  }

  const deleteMenu = async (ID) => {
    const ok = await confirmAction({
      title: '删除菜单',
      message: '此操作将永久删除所有角色下该菜单, 是否继续?'
    })
    if (!ok) {
      toastInfo('已取消删除')
      return
    }
    const res = await deleteBaseMenu({ ID })
    if (res.code === 0) {
      toastSuccess('删除成功!')
      await getTableData()
    }
  }

  // 分配给角色
  const assignRoleDrawerVisible = ref(false)
  const assignMenuRow = ref({})
  const authorityTreeData = ref([])
  const selectedRoleIds = ref([])
  const assignRoleSubmitting = ref(false)
  const defaultRouterAuthorityIds = ref(new Set())

  const openAssignRoleDrawer = async (row) => {
    assignMenuRow.value = row
    defaultRouterAuthorityIds.value = new Set()
    selectedRoleIds.value = []
    assignRoleDrawerVisible.value = true
    try {
      const [authRes, rolesRes] = await Promise.all([
        getAuthorityList(),
        getMenuRoles(row.ID)
      ])
      if (authRes.code === 0) {
        authorityTreeData.value = authRes.data || []
      }
      if (rolesRes.code === 0 && rolesRes.data) {
        if (rolesRes.data.defaultRouterAuthorityIds) {
          defaultRouterAuthorityIds.value = new Set(
            rolesRes.data.defaultRouterAuthorityIds
          )
        }
        selectedRoleIds.value = [...(rolesRes.data.authorityIds || [])]
      }
    } catch {
      toastError('加载菜单角色信息失败')
    }
  }

  const onRoleSelectionChange = (nextIds) => {
    for (const lockedId of defaultRouterAuthorityIds.value) {
      if (!nextIds.includes(lockedId)) {
        toastWarning('作为角色默认首页的菜单不可取消勾选')
        return
      }
    }
    selectedRoleIds.value = nextIds
  }

  const confirmAssignRole = async () => {
    assignRoleSubmitting.value = true
    try {
      const res = await setMenuRoles({
        menuId: assignMenuRow.value.ID,
        authorityIds: selectedRoleIds.value
      })
      if (res.code === 0) {
        toastSuccess('分配成功!')
        assignRoleDrawerVisible.value = false
      }
    } catch {
      toastError('分配失败，请重试')
    } finally {
      assignRoleSubmitting.value = false
    }
  }
</script>
