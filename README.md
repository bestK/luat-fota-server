# FOTA Server

合宙 LuatOS 模组通用固件 OTA 升级服务器，兼容 `update.lua` 客户端协议。内嵌 Vue3 管理面板，单二进制部署，零外部依赖。

适用于所有使用合宙 LuatOS 方案的模组（Air724UG、Air780E 等），只要客户端使用标准 `update.lua` 即可对接。

## 功能

- 固件升级协议：兼容 `update.lua` 自动拼接的请求格式，支持断点续传（Range）
- 差分包生成：集成合宙官方 dfota API，在线生成差分升级包
- 版本管理：按 project_key / core_name / core_version / app_version 匹配升级
- IMEI 白名单：可限制特定设备才能获取更新
- URL 重定向：支持将固件请求 302 到 OSS 等外部存储
- 管理面板：内嵌 Vue3 SPA，通过 `/admin` 访问，支持文件上传、版本配置、差分包生成

## 快速开始

### 环境要求

- Go 1.25+
- Node.js + pnpm（构建前端）
- UPX（可选，压缩二进制）

### 构建

```bash
# Linux/macOS
./build.sh

# Windows PowerShell
./build.ps1
```

环境变量控制构建行为：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `TARGET_OS` | `linux` | 目标操作系统 |
| `TARGET_ARCH` | `amd64` | 目标架构 |
| `SKIP_INSTALL` | `0` | 跳过 pnpm install |
| `SKIP_TEST` | `0` | 跳过 Go 测试 |
| `UPX` | `1` | 是否使用 UPX 压缩 |

产物输出到 `dist/fota-server-{os}-{arch}`。

### 运行

```bash
./fota-server
```

服务启动后：
- 升级接口：`http://localhost:8080/api/site/firmware_upgrade`
- 管理面板：`http://localhost:8080/admin`
- 健康检查：`http://localhost:8080/health`

### 环境变量

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `FOTA_LISTEN` | `:8080` | 监听地址，覆盖配置文件中的 `listen` |
| `ADMIN_PASSWORD` | `admin123` | 管理面板登录密码，生产环境务必修改 |
| `ADMIN_TOKEN` | 随机生成 | API Bearer Token，未设置时启动自动生成并打印到日志 |

## 配置文件

`firmwares.json`（与二进制同目录）：

```json
{
  "listen": ":8080",
  "firmware_dir": "firmware",
  "firmwares": [
    {
      "project_key": "ANTBMS_REMOTE",
      "core_name": "LuatOS-Air_RDA8910_BT_TTS_FLOAT",
      "core_version": 4032,
      "app_version": "1.0.2",
      "filename": "dfota_final_xxx.bin"
    }
  ]
}
```

字段说明：

| 字段 | 类型 | 说明 |
|------|------|------|
| `listen` | string | 监听地址，可被 `FOTA_LISTEN` 环境变量覆盖 |
| `firmware_dir` | string | 固件文件目录，相对于配置文件路径 |
| `firmwares` | array | 版本配置列表 |

### FirmwareEntry 字段

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `project_key` | string | 是 | 项目标识，客户端上报的 project_key |
| `core_name` | string | 是 | 底层固件平台名称 |
| `core_version` | int | 是 | 底包版本号 |
| `app_version` | string | 是 | 应用版本号 |
| `filename` | string | 是 | 固件文件名（位于 firmware_dir 下） |
| `allowed_imeis` | string[] | 否 | IMEI 白名单，为空则不限制 |
| `redirect_url` | string | 否 | 302 重定向 URL（客户端需传 need_oss_url=1） |

## 升级协议

### 客户端请求

```
GET /api/site/firmware_upgrade?project_key=<p>&imei=<i>&firmware_name=<f>&core_version=<c>&dfota=1&version=<v>[&need_oss_url=1]
Range: bytes=<offset>-
```

### 服务器响应

| HTTP 状态 | Body | 含义 |
|-----------|------|------|
| 200 / 206 | 固件二进制 | 有可用更新，返回固件数据 |
| 302 | - | 重定向到外部 URL（需 need_oss_url=1） |
| 200 | `{"code":407}` | 无可用更新 |
| 403 | `{"code":403}` | IMEI 无更新权限 |
| 200 | `{"code":43}` | 固件未就绪，客户端 30s 后重试 |

### 版本匹配逻辑

1. 匹配 `project_key` 和 `core_name`
2. 服务端 `core_version` >= 客户端 `core_version`
3. 同 core_version 时，服务端 `app_version` > 客户端 `version`
4. 检查 IMEI 白名单

## 管理 API

所有管理接口需要 `Authorization: Bearer <token>` 头。

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/admin/login` | 登录，body: `{"password":"xxx"}` |
| GET | `/api/admin/firmwares` | 获取版本列表 |
| POST | `/api/admin/firmwares` | 新增/更新版本 |
| DELETE | `/api/admin/firmwares` | 删除版本 |
| GET | `/api/admin/files` | 获取文件列表 |
| POST | `/api/admin/upload` | 上传固件文件（multipart） |
| DELETE | `/api/admin/files/{name}` | 删除文件 |
| POST | `/api/admin/dfota/generate` | 生成差分包 |

### 差分包生成

```
POST /api/admin/dfota/generate
Content-Type: multipart/form-data

f1: 旧固件文件
f2: 新固件文件
project_key: 项目标识（可选，用于自动创建版本配置）
```

调用合宙官方 API `https://iot.openluat.com/api/site/v2/get_dfota_diff_image` 生成差分包，自动下载并保存到 firmware 目录。如果文件名符合命名规范，会自动创建对应的版本配置。

## 目录结构

```
fota-server/
├── main.go            # 服务端主程序
├── main_test.go       # 测试
├── go.mod
├── firmwares.json     # 配置文件（运行时读写）
├── firmware/          # 固件文件存放目录
├── admin/             # Vue3 管理面板源码
│   ├── src/
│   │   ├── App.vue
│   │   └── components/
│   │       ├── ConfirmDialog.vue
│   │       ├── DfotaGenerator.vue
│   │       ├── FilesList.vue
│   │       ├── FirmwareTable.vue
│   │       ├── Sidebar.vue
│   │       ├── StatsCards.vue
│   │       └── UploadDropzone.vue
│   └── package.json
├── admin-dist/        # 前端构建产物（embed 到二进制）
├── build.ps1          # Windows 构建脚本
├── build.sh           # Linux/macOS 构建脚本
└── dist/              # 最终二进制产物
```

## 问题排查

### 错误代码 -96

客户端报 -96 表示差分包与当前固件不匹配。需要使用正确的旧固件（与设备当前运行版本一致）重新生成差分包。

### 常见问题

- **生成的差分包只有几百字节**：官方 API 返回了错误，检查管理面板的请求日志查看具体原因
- **401 token mismatch**：登录过期，重新登录获取新 token
- **固件文件 404**：确认 `firmware_dir` 配置正确，文件名与版本配置中的 `filename` 一致

## 客户端参考：update.lua

以下是配套的客户端升级模块完整源码，适用于合宙 LuatOS 模组：

```lua
--- 模块功能：远程升级.
-- @module update
-- @author openLuat
-- @license MIT
-- @copyright openLuat
-- @release 2018.03.29

require "misc"
require "http"
require "log"
require "common"

module(..., package.seeall)

-- update 日志级别：0=不打印, 1=仅错误和警告, 2=打印大部分, 3=最详细
local updateLogLevel = 2

--- 设置 update 模块日志级别
-- @number level 0:不打印 1:仅错误和警告 2:大部分 3:最详细
function setLogLevel(level)
    updateLogLevel = level or 2
end

local function ulog(...)
    if updateLogLevel >= 2 then log.info(...) end
end

local function uwarn(...)
    if updateLogLevel >= 1 then log.warn(...) end
end

local function uerror(...)
    if updateLogLevel >= 1 then log.error(...) end
end

local sUpdating,sCbFnc,sUrl,sPeriod,sRedir,sLocation,fotastart
local sProcessedLen = 0
local httpRspCode
local sGetImeiFnc,sDownloadProcessFnc

local updateMsg

local otaBegin

local function httpDownloadCbFnc(result,statusCode,head)
    ulog("update.httpDownloadCbFnc",result,statusCode,head,sCbFnc,sPeriod)
    sys.publish("UPDATE_DOWNLOAD",result,statusCode,head)
end

local function processOta(stepData,totalLen,statusCode)

    if stepData and totalLen then
        if not otaBegin then
            ulog("update.processOta.recv", "status="..tostring(statusCode), "stepLen="..tostring(stepData:len()), "totalLen="..tostring(totalLen), "head="..tostring(stepData:sub(1,32):toHex()))
        end
        if statusCode=="200" or statusCode=="206" then
            -- 拦截服务器以 HTTP 200 返回的 JSON 错误响应（如 code:407 无可用更新）
            if not otaBegin and totalLen <= 200 then
                local code = stepData:match("\"code\":%s*(%d+)")
                if code and code ~= "200" then
                    local msg = stepData:match("\"msg\":%s*\"(.-)\"")
                    httpRspCode = code
                    updateMsg = msg or ("服务器返回错误 code:" .. code)
                    ulog("update.processOta", "服务器JSON响应 code=" .. code, "msg=" .. tostring(msg))
                    sys.publish("LIB_UPDATE_OTA_DOWNLOAD_END", false)
                    return false
                end
            end
            if not otaBegin then sys.publish("LIB_UPDATE_OTA_DOWNLOAD_BEGIN") otaBegin=true end
            local fotaProcessStatus=rtos.fota_process((sProcessedLen+stepData:len()>totalLen) and stepData:sub(1,totalLen-sProcessedLen) or stepData,totalLen)
            if fotaProcessStatus~=0 then
                uerror("update.processOta","fail",fotaProcessStatus,"failFotaProcessStatus")
                uerror("update.processOta","get_fs_free_size: ",rtos.get_fs_free_size()," Bytes")
                updateMsg = "差分包写入失败(code:"..fotaProcessStatus.."),可能与当前固件不匹配"
                sys.publish("LIB_UPDATE_OTA_DOWNLOAD_END",false)
                return false
            else
                sProcessedLen = sProcessedLen + stepData:len()
                if sDownloadProcessFnc then sDownloadProcessFnc(sProcessedLen*100/totalLen) end
                local pct = math.floor(sProcessedLen*100/totalLen)
                if pct >= 100 or pct % 10 == 0 then
                    ulog("update.processOta",totalLen,sProcessedLen,pct.."%")
                end
                if sProcessedLen*100/totalLen>=100 then sys.publish("LIB_UPDATE_OTA_DOWNLOAD_END",true) return true end
            end
        elseif statusCode:sub(1,1)~="3" and stepData:len()==totalLen and totalLen>0 then
            if totalLen<=200 then
                local msg = stepData:match("\"msg\":%s*\"(.-)\"")
                if msg and msg:len()<=200 then
                    if msg:find("\\u") then
                        updateMsg = common.ucs2beToUtf8((msg:gsub("\\u","")):fromHex())
                    else
                        updateMsg = msg
                    end
                    uwarn("update.processOta", "服务器拒绝:", updateMsg)
                end
            end
            httpRspCode = stepData:match("\"code\":%s*(%d+)")
            ulog("update.processOta", "服务器响应码:", httpRspCode, "HTTP:", statusCode)
        end
    end
end

function clientTask()
    sUpdating = true
    while not socket.isReady() do sys.waitUntil("IP_READY_IND") end

    while true do
        local retryCnt = 0
        sProcessedLen = 0
        otaBegin = false
        updateMsg = nil
        while true do
            ulog("update.http.request",sLocation,sUrl,sProcessedLen,fotastart)
            if not fotastart then break end
            local coreVer = rtos.get_version()
            local coreName1,coreName2 = coreVer:match("(.-)_V%d+(_.+)")
            local coreVersion = tonumber(coreVer:match(".-_V(%d+)"))
            httpRspCode = nil

            -- 合宙云平台升级地址
            local iotURL="iot.openluat.com/api/site/firmware_upgrade"
            local customizeUrl
            -- 模块信息
            local moduleInfo="?project_key=".._G.PRODUCT_KEY
            .."&imei="..(sGetImeiFnc and sGetImeiFnc() or misc.getImei())
            .."&firmware_name=".._G.PROJECT.."_"..coreName1..coreName2
            .."&core_version="..coreVersion
            .."&dfota=1&version=".._G.VERSION..(sRedir and "&need_oss_url=1" or "")

            -- 如果自定义升级地址前三位为"###"，则不拼接模块信息
            if sUrl and string.sub(sUrl,1,3)=="###" then
                customizeUrl=string.sub(sUrl,4)
            elseif sUrl then
                customizeUrl=sUrl..moduleInfo
            else
                iotURL=iotURL..moduleInfo
            end

            http.request("GET",
                     sLocation or (customizeUrl or iotURL),
                     nil,{["Range"]="bytes="..sProcessedLen.."-"},nil,60000,httpDownloadCbFnc,processOta)

            local _,result,statusCode,head = sys.waitUntil("UPDATE_DOWNLOAD")
            ulog("update.waitUntil UPDATE_DOWNLOAD",result,statusCode,httpRspCode)
            if result then
                local needBreak
                if statusCode=="200" or statusCode=="206" then
                    needBreak = true
                    local check = rtos.fota_end()
                    ulog("update.rtos.fota_end", check)
                    if sCbFnc then
                        if check == 0 then
                            sCbFnc(true)
                        else
                            updateMsg = updateMsg or "升级包校验失败(fota_end:"..check..")"
                            sCbFnc(false)
                        end
                    else
                        if check == 0 then
                            sys.restart("UPDATE_DOWNLOAD_SUCCESS")
                        end
                    end
                elseif statusCode:sub(1,1)=="3" and head and head["Location"] then
                    sLocation = head["Location"]
                    sys.wait(2000)
                elseif httpRspCode=="43" then
                    ulog("update.clientTask","wait server create fota")
                    sys.wait(30000)
                else
                    ulog("update.rtos.fota_end",rtos.fota_end())
                    if sCbFnc then sCbFnc(false) end
                    needBreak = true
                end

                if needBreak then
                    break
                end
            else
                retryCnt = retryCnt+1
                if updateMsg then
                    rtos.fota_end()
                    if sCbFnc then sCbFnc(false) end
                    break
                end
                if retryCnt==30 then
                    rtos.fota_end()
                    updateMsg = updateMsg or "下载失败，已重试30次仍未成功"
                    if sCbFnc then sCbFnc(false) end
                    break
                end
                sys.wait(2000)
            end
        end

        sProcessedLen = 0

        if sPeriod then
            sys.wait(sPeriod)
            if rtos.fota_start()~=0 then
                uerror("update.request","fota_start fail")
                fotastart = false
            else
                fotastart = true
            end
        else
            break
        end
    end
    sUpdating = false
end

--- 启动远程升级功能
-- @function[opt=nil] cbFnc 升级回调，cbFnc(result)，result 为 true 表示下载成功
-- @string[opt=nil] url 自定义升级服务器地址（不含参数部分）
--   前缀 "###" 表示使用完整 URL 不自动拼接模块信息
-- @number[opt=nil] period 定时升级间隔（毫秒），不设置则仅执行一次
-- @bool[opt=nil] redir 是否请求 302 重定向地址
-- @usage
-- update.request()
-- update.request(cbFnc)
-- update.request(cbFnc, "http://your-server.com/api/site/firmware_upgrade")
-- update.request(cbFnc, nil, 4*3600*1000)
-- update.request(cbFnc, nil, 4*3600*1000, true)
function request(cbFnc,url,period,redir)
    if rtos.fota_start()~=0 then
        uerror("update.request","fota_start fail")
        fotastart = false
        updateMsg = "fota_start fail"
        return false, updateMsg
    else
        fotastart = true
    end
    sCbFnc,sUrl,sPeriod,sRedir = cbFnc or sCbFnc,url or sUrl,period or sPeriod,sRedir or redir
    ulog("update.request",sCbFnc,sUrl,sPeriod,sRedir)
    if not sUpdating then
        sys.taskInit(clientTask)
    end
    return true
end

function setGetImeiCbFnc(cbFnc)
    sGetImeiFnc = cbFnc
end

--- 设置下载进度回调
-- @function cbFnc 回调 cbFnc(step)，step 取值 0-100
function setDownloadProcessCbFnc(cbFnc)
    sDownloadProcessFnc = cbFnc
end

--- 获取升级过程中的错误信息
-- @return string|nil
function getUpdateMsg()
    return updateMsg
end
```

### 客户端接入示例

```lua
-- main.lua
require "update"

-- 使用自建 FOTA 服务器
update.request(function(result)
    if result then
        log.info("update", "升级成功，即将重启")
        sys.restart("OTA_SUCCESS")
    else
        log.warn("update", "升级失败:", update.getUpdateMsg())
    end
end, "http://your-server.com/api/site/firmware_upgrade")
```
