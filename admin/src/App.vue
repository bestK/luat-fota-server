<template>
    <div class="app-shell">
        <div class="toast-container">
            <p v-if="errorMessage" class="toast toast-error"><CircleX :size="16" />{{ errorMessage }}</p>
            <p v-if="successMessage" class="toast toast-success"><CircleCheck :size="16" />{{ successMessage }}</p>
        </div>
        <ConfirmDialog ref="confirmDialog" />
        <section v-if="!token" class="login-page">
            <form class="login-card" @submit.prevent="login">
                <div>
                    <p class="eyebrow">FOTA Console</p>
                    <h1>固件管理后台</h1>
                    <p class="muted">请输入管理密码后访问版本、文件和差分包接口。</p>
                </div>

                <label class="field">
                    <span>管理密码</span>
                    <input v-model="password" type="password" autocomplete="current-password" autofocus />
                </label>

                <button class="primary-btn" type="submit" :disabled="loggingIn">
                    {{ loggingIn ? '登录中...' : '登录' }}
                </button>
            </form>
        </section>

        <template v-else>
            <aside class="sidebar">
                <div class="brand">FOTA</div>
                <button
                    v-for="tab in tabs"
                    :key="tab.key"
                    class="nav-btn"
                    :class="{ active: activeTab === tab.key }"
                    type="button"
                    @click="activeTab = tab.key"
                >
                    {{ tab.label }}
                </button>
                <div class="sidebar-spacer"></div>
                <button class="nav-btn" type="button" :disabled="loading" @click="refreshAll">刷新</button>
                <button class="nav-btn danger" type="button" @click="logout">退出</button>
            </aside>

            <main class="main-panel">
                <header class="topbar">
                    <div>
                        <p class="eyebrow">{{ activeTabLabel }}</p>
                        <h1>{{ activeTabTitle }}</h1>
                    </div>
                    <div class="status-line">
                        <span>{{ firmwares.length }} 个版本</span>
                        <span>{{ files.length }} 个文件</span>
                    </div>
                </header>

                <section class="stats-grid">
                    <div class="stat-card">
                        <span>版本配置</span>
                        <strong>{{ firmwares.length }}</strong>
                    </div>
                    <div class="stat-card">
                        <span>固件文件</span>
                        <strong>{{ files.length }}</strong>
                    </div>
                    <div class="stat-card">
                        <span>IMEI 限制</span>
                        <strong>{{ restrictedFirmwareCount }}</strong>
                    </div>
                    <div class="stat-card">
                        <span>未引用文件</span>
                        <strong>{{ orphanFileCount }}</strong>
                    </div>
                </section>

                <section v-if="activeTab === 'firmwares'" class="content-card">
                    <div class="section-head">
                        <div>
                            <h2>版本列表</h2>
                        </div>
                        <div class="toolbar">
                            <input
                                v-model.trim="searchText"
                                class="search-input"
                                placeholder="搜索项目、平台、版本、文件"
                            />
                            <button class="secondary-btn" type="button" @click="openCreateFirmware">新增版本</button>
                        </div>
                    </div>

                    <div class="table-wrap">
                        <table>
                            <thead>
                                <tr>
                                    <th>项目</th>
                                    <th>平台</th>
                                    <th>底包版本</th>
                                    <th>应用版本</th>
                                    <th>文件</th>
                                    <th>IMEI</th>
                                    <th>重定向</th>
                                    <th class="right">操作</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr v-for="fw in filteredFirmwares" :key="firmwareKey(fw)">
                                    <td>{{ fw.project_key }}</td>
                                    <td>{{ fw.core_name }}</td>
                                    <td>{{ fw.core_version }}</td>
                                    <td>{{ fw.app_version }}</td>
                                    <td class="mono">{{ fw.filename }}</td>
                                    <td>{{ (fw.allowed_imeis || []).length || '不限' }}</td>
                                    <td class="mono">{{ fw.redirect_url || '-' }}</td>
                                    <td class="actions">
                                        <button type="button" @click="openEditFirmware(fw)">编辑</button>
                                        <button type="button" class="danger-text" @click="removeFirmware(fw)">
                                            删除
                                        </button>
                                    </td>
                                </tr>
                                <tr v-if="filteredFirmwares.length === 0">
                                    <td colspan="8" class="empty-cell">暂无版本配置</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </section>

                <section v-if="activeTab === 'files'" class="content-card">
                    <div class="section-head">
                        <div>
                            <h2>文件列表</h2>
                        </div>
                        <div class="toolbar">
                            <input v-model.trim="fileSearchText" class="search-input" placeholder="搜索文件名" />
                            <button class="secondary-btn" type="button" @click="openUploadDialog">上传文件</button>
                        </div>
                    </div>

                    <div class="table-wrap">
                        <table>
                            <thead>
                                <tr>
                                    <th>文件名</th>
                                    <th>大小</th>
                                    <th>引用状态</th>
                                    <th class="right">操作</th>
                                </tr>
                            </thead>
                            <tbody>
                                <tr v-for="file in filteredFiles" :key="file.name">
                                    <td class="mono">{{ file.name }}</td>
                                    <td>{{ formatSize(file.size) }}</td>
                                    <td>{{ referencedFilenames.has(file.name) ? '已引用' : '未引用' }}</td>
                                    <td class="actions">
                                        <button type="button" class="danger-text" @click="removeFile(file.name)">
                                            删除
                                        </button>
                                    </td>
                                </tr>
                                <tr v-if="filteredFiles.length === 0">
                                    <td colspan="4" class="empty-cell">暂无固件文件</td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </section>

                <section v-if="activeTab === 'dfota'" class="content-card">
                    <div class="section-head">
                        <div>
                            <h2>差分包生成</h2>
                        </div>
                    </div>

                    <div class="dfota-grid">
                        <label class="field">
                            <span>项目标识（可选，用于自动生成版本配置）</span>
                            <input v-model.trim="dfotaForm.project_key" placeholder="例如 ANTBMS_REMOTE" />
                        </label>
                        <div class="dfota-files-grid">
                            <div class="field">
                                <span>旧固件 f1</span>
                                <UploadDropzone
                                    v-model="dfotaForm.f1"
                                    :disabled="generatingDfota"
                                    :status="generatingDfota ? '生成中...' : dfotaResult ? '已完成' : '已选择'"
                                    title="拖拽旧固件到这里"
                                    description="用于生成差分包的基线固件"
                                />
                            </div>
                            <div class="field">
                                <span>新固件 f2</span>
                                <UploadDropzone
                                    v-model="dfotaForm.f2"
                                    :disabled="generatingDfota"
                                    :status="generatingDfota ? '生成中...' : dfotaResult ? '已完成' : '已选择'"
                                    title="拖拽新固件到这里"
                                    description="用于生成差分包的目标固件"
                                />
                            </div>
                        </div>
                        <button
                            class="primary-btn"
                            type="button"
                            :disabled="!dfotaForm.f1 || !dfotaForm.f2 || generatingDfota"
                            @click="generateDfota"
                        >
                            {{ generatingDfota ? '生成中...' : '生成差分包' }}
                        </button>
                    </div>

                    <div v-if="dfotaResult" class="result-box">
                        <h3>生成完成</h3>
                        <p>
                            文件名：<span class="mono">{{ dfotaResult.filename }}</span>
                        </p>
                        <p>大小：{{ formatSize(dfotaResult.size) }}</p>
                        <p v-if="dfotaResult.auto_entry">已自动创建版本配置。</p>
                    </div>

                    <div v-if="dfotaLog.length" class="request-log">
                        <h3>请求日志</h3>
                        <pre class="log-content"><template v-for="(entry, i) in dfotaLog" :key="i">{{ entry }}
</template></pre>
                    </div>
                </section>
            </main>

            <div v-if="firmwareDialogOpen" class="modal-mask" @click.self="closeFirmwareDialog">
                <form class="modal-card" @submit.prevent="saveFirmwareForm">
                    <div class="section-head compact">
                        <div>
                            <h2>{{ editingFirmware ? '编辑版本' : '新增版本' }}</h2>
                            <p>保存到 /api/admin/firmwares</p>
                        </div>
                        <button type="button" class="text-btn" @click="closeFirmwareDialog">关闭</button>
                    </div>

                    <div class="form-grid">
                        <label class="field">
                            <span>project_key *</span>
                            <input v-model.trim="firmwareForm.project_key" required />
                        </label>
                        <label class="field">
                            <span>core_name *</span>
                            <input v-model.trim="firmwareForm.core_name" required />
                        </label>
                        <label class="field">
                            <span>core_version *</span>
                            <input v-model.number="firmwareForm.core_version" type="number" min="0" required />
                        </label>
                        <label class="field">
                            <span>app_version *</span>
                            <input v-model.trim="firmwareForm.app_version" required />
                        </label>
                        <label class="field wide">
                            <span>filename *</span>
                            <select v-model="firmwareForm.filename" required>
                                <option value="" disabled>请选择已上传文件</option>
                                <option v-for="file in files" :key="file.name" :value="file.name">
                                    {{ file.name }}（{{ formatSize(file.size) }}）
                                </option>
                            </select>
                        </label>
                        <label class="field wide">
                            <span>redirect_url</span>
                            <input v-model.trim="firmwareForm.redirect_url" placeholder="为空时返回本地文件" />
                        </label>
                        <label class="field wide">
                            <span>allowed_imeis</span>
                            <textarea
                                v-model="firmwareForm.allowed_imeis_text"
                                rows="5"
                                placeholder="一行一个，也支持逗号、分号或空白分隔"
                            ></textarea>
                        </label>
                    </div>

                    <div class="modal-actions">
                        <button type="button" class="text-btn" @click="closeFirmwareDialog">取消</button>
                        <button type="submit" class="primary-btn" :disabled="savingFirmware">
                            {{ savingFirmware ? '保存中...' : '保存' }}
                        </button>
                    </div>
                </form>
            </div>

            <div v-if="uploadDialogOpen" class="modal-mask" @click.self="closeUploadDialog">
                <div class="modal-card">
                    <div class="section-head compact">
                        <div>
                            <h2>上传文件</h2>
                            <p>上传到 /api/admin/upload，支持拖拽或点击选择。</p>
                        </div>
                        <button type="button" class="text-btn" :disabled="uploading" @click="closeUploadDialog">
                            关闭
                        </button>
                    </div>

                    <UploadDropzone
                        v-model="uploadFileObject"
                        :disabled="uploading"
                        :status="uploading ? '上传中...' : '待上传'"
                        title="拖拽固件文件到这里"
                        description="也可以点击此区域手动选择"
                    />

                    <div class="modal-actions">
                        <button type="button" class="text-btn" :disabled="uploading" @click="closeUploadDialog">
                            取消
                        </button>
                        <button
                            class="primary-btn"
                            type="button"
                            :disabled="!uploadFileObject || uploading"
                            @click="uploadSelectedFile"
                        >
                            {{ uploading ? '上传中...' : '上传' }}
                        </button>
                    </div>
                </div>
            </div>
        </template>
    </div>
</template>

<script setup>
import { CircleCheck, CircleX } from 'lucide-vue-next';
import { computed, onMounted, reactive, ref } from 'vue';
import ConfirmDialog from './components/ConfirmDialog.vue';
import UploadDropzone from './components/UploadDropzone.vue';

const confirmDialog = ref(null);

const token = ref(localStorage.getItem('admin_token') || '');
const password = ref('');
const activeTab = ref('firmwares');
const firmwares = ref([]);
const files = ref([]);
const searchText = ref('');
const fileSearchText = ref('');
const errorMessage = ref('');
const successMessage = ref('');
const loading = ref(false);
const loggingIn = ref(false);
const uploading = ref(false);
const uploadFileObject = ref(null);
const uploadDialogOpen = ref(false);
const firmwareDialogOpen = ref(false);
const editingFirmware = ref(null);
const savingFirmware = ref(false);
const generatingDfota = ref(false);
const dfotaResult = ref(null);
const dfotaLog = ref([]);

const tabs = [
    { key: 'firmwares', label: '版本' },
    { key: 'files', label: '文件' },
    { key: 'dfota', label: '差分包' }
];

const firmwareForm = reactive({
    project_key: '',
    core_name: '',
    core_version: 0,
    app_version: '',
    filename: '',
    redirect_url: '',
    allowed_imeis_text: ''
});

const dfotaForm = reactive({
    project_key: '',
    f1: null,
    f2: null
});

const activeTabLabel = computed(() => tabs.find(tab => tab.key === activeTab.value)?.label || '');
const activeTabTitle = computed(() => {
    if (activeTab.value === 'files') return '固件文件';
    if (activeTab.value === 'dfota') return '差分包生成';
    return '版本配置';
});
const referencedFilenames = computed(() => new Set(firmwares.value.map(item => item.filename).filter(Boolean)));
const restrictedFirmwareCount = computed(
    () => firmwares.value.filter(item => (item.allowed_imeis || []).length > 0).length
);
const orphanFileCount = computed(() => files.value.filter(file => !referencedFilenames.value.has(file.name)).length);

const filteredFirmwares = computed(() => {
    const keyword = searchText.value.toLowerCase();
    if (!keyword) return firmwares.value;
    return firmwares.value.filter(item =>
        [
            item.project_key,
            item.core_name,
            item.core_version,
            item.app_version,
            item.filename,
            item.redirect_url,
            ...(item.allowed_imeis || [])
        ]
            .map(value => String(value || '').toLowerCase())
            .some(value => value.includes(keyword))
    );
});

const filteredFiles = computed(() => {
    const keyword = fileSearchText.value.toLowerCase();
    if (!keyword) return files.value;
    return files.value.filter(file => file.name.toLowerCase().includes(keyword));
});

function setToken(value) {
    token.value = value;
    if (value) {
        localStorage.setItem('admin_token', value);
    } else {
        localStorage.removeItem('admin_token');
    }
}

function showSuccess(message) {
    successMessage.value = message;
    window.setTimeout(() => {
        if (successMessage.value === message) successMessage.value = '';
    }, 3000);
}

function showError(message) {
    errorMessage.value = message;
    window.setTimeout(() => {
        if (errorMessage.value === message) errorMessage.value = '';
    }, 5000);
}

async function api(path, options = {}) {
    errorMessage.value = '';
    const headers = { ...(options.headers || {}) };
    if (token.value) headers.Authorization = `Bearer ${token.value}`;

    const response = await fetch(path, { ...options, headers });
    const data = await response.json().catch(() => null);

    if (response.status === 401) {
        setToken('');
        showError('登录过期，请重新登录');
        throw new Error('登录过期，请重新登录');
    }
    if (!response.ok) {
        throw new Error(data?.msg || response.statusText || '请求失败');
    }
    return data;
}

async function runRequest(fn) {
    try {
        return await fn();
    } catch (error) {
        showError(error.message || '请求失败');
        throw error;
    }
}

async function login() {
    loggingIn.value = true;
    try {
        const data = await runRequest(() =>
            api('/api/admin/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ password: password.value })
            })
        );
        setToken(data.token);
        password.value = '';
        await refreshAll();
    } finally {
        loggingIn.value = false;
    }
}

function logout() {
    setToken('');
    firmwares.value = [];
    files.value = [];
}

async function refreshAll() {
    loading.value = true;
    try {
        await Promise.all([loadFirmwares(), loadFiles()]);
    } finally {
        loading.value = false;
    }
}

async function loadFirmwares() {
    const data = await runRequest(() => api('/api/admin/firmwares'));
    firmwares.value = data?.firmwares || [];
}

async function loadFiles() {
    const data = await runRequest(() => api('/api/admin/files'));
    files.value = (data?.files || []).sort((a, b) => a.name.localeCompare(b.name));
}

function firmwareKey(item) {
    return [item.project_key, item.core_name, item.core_version, item.app_version, item.filename].join('|');
}

function resetFirmwareForm() {
    Object.assign(firmwareForm, {
        project_key: '',
        core_name: '',
        core_version: 0,
        app_version: '',
        filename: '',
        redirect_url: '',
        allowed_imeis_text: ''
    });
}

function openCreateFirmware() {
    editingFirmware.value = null;
    resetFirmwareForm();
    firmwareDialogOpen.value = true;
}

function openEditFirmware(item) {
    editingFirmware.value = { ...item, allowed_imeis: [...(item.allowed_imeis || [])] };
    Object.assign(firmwareForm, {
        project_key: item.project_key || '',
        core_name: item.core_name || '',
        core_version: item.core_version || 0,
        app_version: item.app_version || '',
        filename: item.filename || '',
        redirect_url: item.redirect_url || '',
        allowed_imeis_text: (item.allowed_imeis || []).join('\n')
    });
    firmwareDialogOpen.value = true;
}

function closeFirmwareDialog() {
    firmwareDialogOpen.value = false;
}

function buildFirmwarePayload() {
    return {
        project_key: firmwareForm.project_key,
        core_name: firmwareForm.core_name,
        core_version: Number(firmwareForm.core_version) || 0,
        app_version: firmwareForm.app_version,
        filename: firmwareForm.filename,
        allowed_imeis: parseAllowedImeis(firmwareForm.allowed_imeis_text),
        redirect_url: firmwareForm.redirect_url
    };
}

async function saveFirmwareForm() {
    savingFirmware.value = true;
    try {
        const payload = buildFirmwarePayload();
        if (editingFirmware.value) {
            await runRequest(() =>
                api('/api/admin/firmwares', {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ old: editingFirmware.value, new: payload })
                })
            );
        } else {
            await runRequest(() =>
                api('/api/admin/firmwares', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(payload)
                })
            );
        }
        await loadFirmwares();
        closeFirmwareDialog();
        showSuccess('版本已保存');
    } finally {
        savingFirmware.value = false;
    }
}

async function removeFirmware(item) {
    const ok = await confirmDialog.value.open({
        title: '删除版本',
        message: `确认删除版本 ${item.project_key}/${item.core_name} ${item.app_version}？\n如果文件未被其他版本引用，后端会同时删除固件文件。`,
        confirmText: '删除',
        variant: 'danger'
    });
    if (!ok) return;
    await runRequest(() =>
        api('/api/admin/firmwares', {
            method: 'DELETE',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(item)
        })
    );
    await refreshAll();
    showSuccess('版本已删除');
}

function openUploadDialog() {
    uploadFileObject.value = null;
    uploadDialogOpen.value = true;
}

function closeUploadDialog() {
    if (uploading.value) return;
    uploadFileObject.value = null;
    uploadDialogOpen.value = false;
}

async function uploadSelectedFile() {
    if (!uploadFileObject.value) return;
    uploading.value = true;
    try {
        const form = new FormData();
        form.append('file', uploadFileObject.value);
        const data = await runRequest(() => api('/api/admin/upload', { method: 'POST', body: form }));
        uploadFileObject.value = null;
        uploadDialogOpen.value = false;
        await refreshAll();
        showSuccess(data?.auto_entry ? '文件已上传，版本配置已自动创建' : '文件已上传');
    } finally {
        uploading.value = false;
    }
}

async function removeFile(name) {
    const used = referencedFilenames.value.has(name);
    const ok = await confirmDialog.value.open({
        title: '删除文件',
        message: used ? `文件 ${name} 正被版本配置引用，确认删除？` : `确认删除文件 ${name}？`,
        confirmText: '删除',
        variant: 'danger'
    });
    if (!ok) return;
    await runRequest(() => api(`/api/admin/files/${encodeURIComponent(name)}`, { method: 'DELETE' }));
    await loadFiles();
    showSuccess('文件已删除');
}

async function generateDfota() {
    if (!dfotaForm.f1 || !dfotaForm.f2) return;
    generatingDfota.value = true;
    dfotaResult.value = null;
    dfotaLog.value = [];
    try {
        const form = new FormData();
        form.append('f1', dfotaForm.f1);
        form.append('f2', dfotaForm.f2);
        if (dfotaForm.project_key) form.append('project_key', dfotaForm.project_key);

        const ts = () => new Date().toLocaleTimeString();
        dfotaLog.value.push(`[${ts()}] POST /api/admin/dfota/generate`);
        dfotaLog.value.push(`[${ts()}]   f1: ${dfotaForm.f1.name} (${formatSize(dfotaForm.f1.size)})`);
        dfotaLog.value.push(`[${ts()}]   f2: ${dfotaForm.f2.name} (${formatSize(dfotaForm.f2.size)})`);
        if (dfotaForm.project_key) dfotaLog.value.push(`[${ts()}]   project_key: ${dfotaForm.project_key}`);

        const data = await runRequest(() => api('/api/admin/dfota/generate', { method: 'POST', body: form }));

        dfotaLog.value.push(`[${ts()}] 官方API响应: status=${data.api_status}, content-type=${data.api_content_type}`);
        dfotaLog.value.push(`[${ts()}] 生成文件: ${data.filename} (${formatSize(data.size)})`);
        if (data.auto_entry) dfotaLog.value.push(`[${ts()}] 已自动创建版本配置`);
        dfotaResult.value = data;
        await refreshAll();
        showSuccess('差分包已生成');
    } catch (error) {
        const ts = () => new Date().toLocaleTimeString();
        dfotaLog.value.push(`[${ts()}] Error: ${error.message}`);
    } finally {
        generatingDfota.value = false;
    }
}

function parseAllowedImeis(value) {
    return String(value || '')
        .split(/[\s,，;；]+/)
        .map(item => item.trim())
        .filter(Boolean);
}

function formatSize(value) {
    const size = Number(value) || 0;
    if (size < 1024) return `${size} B`;
    if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`;
    return `${(size / 1024 / 1024).toFixed(1)} MB`;
}

onMounted(() => {
    if (token.value) refreshAll();
});
</script>

<style scoped>
.app-shell {
    min-height: 100vh;
    background: #080808;
    color: #f4f4f5;
}
.login-page {
    min-height: 100vh;
    display: grid;
    place-items: center;
    padding: 24px;
}
.login-card,
.content-card,
.modal-card {
    background: #111113;
    border: 1px solid #27272a;
    border-radius: 18px;
    box-shadow: 0 24px 80px rgba(0, 0, 0, 0.4);
}
.login-card {
    width: min(420px, 100%);
    display: grid;
    gap: 22px;
    padding: 32px;
}
.eyebrow {
    margin-bottom: 8px;
    color: #a1a1aa;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.12em;
    text-transform: uppercase;
}
h1,
h2,
h3,
p {
    margin: 0;
}
h1 {
    font-size: 28px;
    line-height: 1.2;
}
h2 {
    font-size: 20px;
}
.muted,
.section-head p {
    color: #a1a1aa;
}
.sidebar {
    position: fixed;
    inset: 0 auto 0 0;
    width: 220px;
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 22px 16px;
    background: #0d0d0f;
    border-right: 1px solid #27272a;
}
.brand {
    margin-bottom: 18px;
    font-size: 20px;
    font-weight: 800;
    letter-spacing: 0.08em;
}
.sidebar-spacer {
    flex: 1;
}
.nav-btn,
.primary-btn,
.secondary-btn,
.text-btn,
.file-button,
.actions button {
    border: 0;
    border-radius: 10px;
    font: inherit;
    cursor: pointer;
    white-space: nowrap;
}
.nav-btn {
    padding: 11px 12px;
    background: transparent;
    color: #a1a1aa;
    text-align: left;
}
.nav-btn:hover,
.nav-btn.active {
    background: #1f1f22;
    color: #fff;
}
.nav-btn.danger:hover,
.danger-text {
    color: #ef4444;
}
.main-panel {
    min-height: 100vh;
    margin-left: 220px;
    padding: 28px;
    display: grid;
    align-content: start;
    gap: 22px;
}
.topbar,
.section-head,
.toolbar,
.modal-actions,
.status-line {
    display: flex;
    align-items: center;
}
.topbar,
.section-head {
    justify-content: space-between;
    gap: 20px;
}
.status-line,
.toolbar,
.modal-actions {
    gap: 12px;
}
.status-line span {
    padding: 6px 10px;
    border: 1px solid #27272a;
    border-radius: 999px;
    color: #a1a1aa;
    font-size: 12px;
}
.stats-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
}
.stat-card {
    padding: 18px;
    border: 1px solid #27272a;
    border-radius: 16px;
    background: #101012;
}
.stat-card span {
    display: block;
    margin-bottom: 10px;
    color: #a1a1aa;
}
.stat-card strong {
    font-size: 28px;
}
.toast-container {
    position: fixed;
    top: 16px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 9999;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    pointer-events: none;
}
.toast {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 20px;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 500;
    pointer-events: auto;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.4);
}
.toast-error {
    color: #fecaca;
    border: 1px solid rgba(248, 113, 113, 0.4);
    background: rgba(127, 29, 29, 0.9);
}
.toast-success {
    color: #bbf7d0;
    border: 1px solid rgba(134, 239, 172, 0.35);
    background: rgba(20, 83, 45, 0.9);
}
.content-card {
    padding: 20px;
    display: grid;
    gap: 18px;
}
.compact {
    margin-bottom: 18px;
}
.search-input,
.field input,
.field select,
.field textarea {
    width: 100%;
    border: 1px solid #3f3f46;
    border-radius: 10px;
    background: #09090b;
    color: #f4f4f5;
    outline: none;
}
.search-input,
.field input,
.field select {
    height: 40px;
    padding: 0 12px;
}
.field textarea {
    padding: 10px 12px;
    resize: vertical;
}
.field {
    display: grid;
    gap: 8px;
}
.field span {
    color: #d4d4d8;
    font-size: 13px;
    font-weight: 600;
}
.primary-btn,
.secondary-btn,
.file-button {
    height: 40px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0 16px;
    font-weight: 700;
    white-space: nowrap;
    flex-shrink: 0;
}
.primary-btn {
    background: #fff;
    color: #09090b;
}
.secondary-btn,
.file-button {
    border: 1px solid #3f3f46;
    background: #18181b;
    color: #f4f4f5;
}
button:disabled {
    opacity: 0.45;
    cursor: not-allowed;
}
.result-box {
    padding: 16px;
    border: 1px dashed #3f3f46;
    border-radius: 14px;
    background: #09090b;
}
.request-log {
    padding: 16px;
    border: 1px solid #27272a;
    border-radius: 14px;
    background: #09090b;
}
.request-log h3 {
    margin-bottom: 10px;
    font-size: 13px;
    color: #a1a1aa;
}
.log-content {
    margin: 0;
    max-height: 200px;
    overflow: auto;
    color: #d4d4d8;
    font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
    font-size: 12px;
    line-height: 1.6;
    white-space: pre-wrap;
    word-break: break-all;
}
.table-wrap {
    overflow: auto;
    border: 1px solid #27272a;
    border-radius: 14px;
}
table {
    width: 100%;
    border-collapse: collapse;
    min-width: 860px;
}
th,
td {
    padding: 13px 14px;
    border-bottom: 1px solid #27272a;
    text-align: left;
    vertical-align: top;
}
th {
    background: #18181b;
    color: #a1a1aa;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
}
tr:last-child td {
    border-bottom: 0;
}
.right,
.actions {
    text-align: right;
}
.actions {
    white-space: nowrap;
}
.actions button,
.text-btn {
    padding: 6px 9px;
    background: transparent;
    color: #e4e4e7;
}
.actions button:hover,
.text-btn:hover {
    background: #27272a;
}
.empty-cell {
    color: #71717a;
    text-align: center;
}
.mono {
    font-family: 'Geist Mono', Consolas, monospace;
    font-size: 12px;
    word-break: break-all;
}
.dfota-grid,
.form-grid,
.dfota-files-grid {
    display: grid;
    gap: 16px;
}
.dfota-grid {
    max-width: 960px;
}
.dfota-files-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
}
.form-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
}
.wide {
    grid-column: 1 / -1;
}
.modal-mask {
    position: fixed;
    inset: 0;
    display: grid;
    place-items: center;
    padding: 24px;
    background: rgba(0, 0, 0, 0.72);
}
.modal-card {
    width: min(760px, 100%);
    max-height: calc(100vh - 48px);
    overflow: auto;
    padding: 22px;
}
.modal-actions {
    justify-content: flex-end;
    margin-top: 20px;
}
@media (max-width: 900px) {
    .sidebar {
        position: static;
        width: 100%;
        flex-direction: row;
        align-items: center;
    }
    .sidebar-spacer {
        display: none;
    }
    .main-panel {
        margin-left: 0;
        padding: 18px;
    }
    .stats-grid,
    .form-grid,
    .dfota-files-grid {
        grid-template-columns: 1fr;
    }
    .topbar,
    .section-head,
    .toolbar {
        align-items: stretch;
        flex-direction: column;
    }
}
</style>
