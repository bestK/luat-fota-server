package main

import "testing"

func TestIMEIAllowed(t *testing.T) {
	t.Parallel()

	if !imeiAllowed("123456789012345", nil) {
		t.Fatal("空 IMEI 白名单应表示不限制")
	}
	if !imeiAllowed("123456789012345", []string{" 123456789012345 "}) {
		t.Fatal("应匹配去除首尾空白后的 IMEI")
	}
	if imeiAllowed("123456789012345", []string{"864000000000000"}) {
		t.Fatal("不在白名单内的 IMEI 不应允许更新")
	}
	if imeiAllowed("", []string{"123456789012345"}) {
		t.Fatal("配置白名单后，空 IMEI 不应允许更新")
	}
}

func TestFindUpdateFiltersByIMEI(t *testing.T) {
	t.Parallel()

	config := &Server{
		Firmwares: []FirmwareEntry{
			{
				ProjectKey:   "project",
				CoreName:     "air724ug",
				CoreVersion:  4030,
				AppVersion:   "1.1.0",
				Filename:     "blocked.bin",
				AllowedIMEIs: []string{"864000000000000"},
			},
			{
				ProjectKey:   "project",
				CoreName:     "air724ug",
				CoreVersion:  4030,
				AppVersion:   "1.1.0",
				Filename:     "allowed.bin",
				AllowedIMEIs: []string{"123456789012345"},
			},
		},
	}

	entry, match := config.findUpdate("project", "123456789012345", "air724ug", 4030, "1.0.0")
	if match != matchFound {
		t.Fatal("白名单匹配的 IMEI 应允许获取更新")
	}
	if entry.Filename != "allowed.bin" {
		t.Fatalf("应跳过 IMEI 不匹配的版本，实际匹配到 %q", entry.Filename)
	}

	if _, match := config.findUpdate("project", "111111111111111", "air724ug", 4030, "1.0.0"); match != matchForbidden {
		t.Fatal("IMEI 不匹配时应返回无权限匹配状态")
	}

	if _, match := config.findUpdate("project", "123456789012345", "air724ug", 4030, "1.2.0"); match != matchNone {
		t.Fatal("版本无更新时应返回无更新匹配状态")
	}
}

func TestExtractCoreName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		firmwareName string
		projectKey   string
		want         string
	}{
		{"ANTBMS_REMOTE_LuatOS-Air_RDA8910_BT_TTS_FLOAT", "ANTBMS_REMOTE", "LuatOS-Air_RDA8910_BT_TTS_FLOAT"},
		{"ANTBMSREMOTE_LuatOS-Air_RDA8910_BT_TTS_FLOAT", "ANTBMSREMOTE", "LuatOS-Air_RDA8910_BT_TTS_FLOAT"},
		{"MYPROJECT_LuatOS-Air_RDA8910", "MYPROJECT", "LuatOS-Air_RDA8910"},
		{"unknown_firmware", "OTHER", "unknown_firmware"},
	}

	for _, tc := range cases {
		got := extractCoreName(tc.firmwareName, tc.projectKey)
		if got != tc.want {
			t.Errorf("extractCoreName(%q, %q) = %q, want %q", tc.firmwareName, tc.projectKey, got, tc.want)
		}
	}
}

func TestParseDfotaFilename(t *testing.T) {
	t.Parallel()

	cases := []struct {
		filename    string
		wantProject string
		wantCore    string
		wantCoreVer int
		wantAppVer  string
	}{
		{
			"ANTBMS_REMOTE_1.0.1_LuatOS-Air_V4032_RDA8910_BT_TTS_FLOAT.dfota.bin",
			"ANTBMS_REMOTE", "LuatOS-Air_RDA8910_BT_TTS_FLOAT", 4032, "1.0.1",
		},
		{
			"ANTBMSREMOTE_1.0.1_LuatOS-Air_V4032_RDA8910_BT_TTS_FLOAT.dfota.bin",
			"ANTBMSREMOTE", "LuatOS-Air_RDA8910_BT_TTS_FLOAT", 4032, "1.0.1",
		},
		{
			"MYAPP_2.3.4_LuatOS-Air_V4028_RDA8910.dfota.bin",
			"MYAPP", "LuatOS-Air_RDA8910", 4028, "2.3.4",
		},
	}

	for _, tc := range cases {
		entry, err := parseDfotaFilename(tc.filename)
		if err != nil {
			t.Fatalf("parseDfotaFilename(%q) error: %v", tc.filename, err)
		}
		if entry.ProjectKey != tc.wantProject {
			t.Errorf("parseDfotaFilename(%q).ProjectKey = %q, want %q", tc.filename, entry.ProjectKey, tc.wantProject)
		}
		if entry.CoreName != tc.wantCore {
			t.Errorf("parseDfotaFilename(%q).CoreName = %q, want %q", tc.filename, entry.CoreName, tc.wantCore)
		}
		if entry.CoreVersion != tc.wantCoreVer {
			t.Errorf("parseDfotaFilename(%q).CoreVersion = %d, want %d", tc.filename, entry.CoreVersion, tc.wantCoreVer)
		}
		if entry.AppVersion != tc.wantAppVer {
			t.Errorf("parseDfotaFilename(%q).AppVersion = %q, want %q", tc.filename, entry.AppVersion, tc.wantAppVer)
		}
	}
}

func TestEndToEndCoreNameMatch(t *testing.T) {
	t.Parallel()

	// 模拟：上传文件解析出 entry，设备请求时 extractCoreName 的结果应该匹配
	filename := "ANTBMS_REMOTE_1.0.1_LuatOS-Air_V4032_RDA8910_BT_TTS_FLOAT.dfota.bin"
	entry, err := parseDfotaFilename(filename)
	if err != nil {
		t.Fatal(err)
	}

	// 设备端发来的 firmware_name（Lua 拼接结果）
	deviceFirmwareName := "ANTBMS_REMOTE_LuatOS-Air_RDA8910_BT_TTS_FLOAT"
	clientCoreName := extractCoreName(deviceFirmwareName, "ANTBMS_REMOTE")

	if clientCoreName != entry.CoreName {
		t.Fatalf("core_name 不匹配: 设备端=%q, 配置=%q", clientCoreName, entry.CoreName)
	}

	// 同样测试无下划线的项目名
	filename2 := "ANTBMSREMOTE_1.0.1_LuatOS-Air_V4032_RDA8910_BT_TTS_FLOAT.dfota.bin"
	entry2, err := parseDfotaFilename(filename2)
	if err != nil {
		t.Fatal(err)
	}
	clientCoreName2 := extractCoreName("ANTBMSREMOTE_LuatOS-Air_RDA8910_BT_TTS_FLOAT", "ANTBMSREMOTE")
	if clientCoreName2 != entry2.CoreName {
		t.Fatalf("core_name 不匹配 (无下划线): 设备端=%q, 配置=%q", clientCoreName2, entry2.CoreName)
	}
}
