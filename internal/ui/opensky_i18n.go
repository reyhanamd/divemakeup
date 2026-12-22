package ui

import (
	"fmt"
	"strings"

	"github.com/web-casa/divemakeup/internal/config"
)

// openskySetupCopy holds clean-room Opensky 0.9.9 Setup & Practice Coach copy.
// Follows DESIGN.md copy rules: sentence case, curly quotes, plain verbs, zero jargon,
// zero exclamation marks, zero emoji, zero "please", zero "oops".
type openskySetupCopy struct {
	// Common navigation
	Back     string
	Continue string
	Skip     string
	NotNow   string
	TryAgain string
	Cancel   string
	Resume   string
	Save     string
	Connect  string

	// Step 1: Welcome
	WelcomeTitle string
	WelcomeBody  string
	WelcomeCTA   string
	Task1        string
	Task2        string
	Task3        string

	// Step 2: Mic
	MicTitle         string
	MicBody          string
	MicTurnOn        string
	MicSkip          string
	MicOffTitle      string
	MicOffBody       string
	MicOffOpenBtn    string
	LinuxVoiceTitle  string
	LinuxVoiceBody   string
	LinuxTypeInstead string

	// Step 3: Voice try / Voice heard
	VoiceTryCardTitle string
	VoiceRow1Title    string
	VoiceRow1Sub      string
	VoiceRow2Title    string
	VoiceRow2Sub      string
	VoiceRow3Title    string
	VoiceRow3Sub      string
	VoiceRow4Title    string
	VoiceRow4Sub      string
	VoiceRow5Title    string
	VoiceRow5Sub      string
	VoiceRow6Title    string
	VoiceRow6Sub      string
	VoiceTryTitle     string
	VoiceTryBody      string
	VoiceTrySilent    string
	VoiceHeardBar     string
	VoiceHeardTitle   string
	VoiceHeardBody    string
	VoiceTryTapHint   string

	// Step 4: Choose AI grid
	AITitle         string
	AISub           string
	AIDecideLater   string
	HeroBadge       string
	HeroTitle       string
	HeroSub         string
	LocalCardTitle  string
	LocalCardSub    string
	KeyCardTitle    string
	KeyCardSub      string
	ServerCardTitle string
	ServerCardSub   string

	// Step 4a: ChatGPT
	ChatGPTTitle      string
	ChatGPTSub        string
	ChatGPTStep1      string
	ChatGPTStep1Sub   string
	ChatGPTStep2      string
	ChatGPTStep2Sub   string
	ChatGPTStep3      string
	ChatGPTStep3Sub   string
	ChatGPTAdded      string
	ChatGPTWaiting    string
	ChatGPTConnected  string
	ChatGPTDoneTitle  string
	ChatGPTDoneSub    string
	ChatGPTSignInBtn  string
	ChatGPTOffTitle   string
	ChatGPTOffBody    string
	ChatGPTChooseDiff string

	// Step 4b: Local Qwen3-VL
	LocalTitle         string
	LocalSub           string
	LocalMemLabel      string
	LocalMemNeeds      string
	LocalDiskLabel     string
	LocalDiskNeeds     string
	LocalModelTitle    string
	LocalModelSub      string
	LocalDownloadBtn   string
	LocalContinueBgBtn string
	LocalStoppedTitle  string
	LocalStoppedBody   string
	LocalSpaceTitle    string
	LocalSpaceBody     string
	LocalCheckAgainBtn string
	LocalOfTotalFmt    string
	LocalUseAnotherAI  string
	LocalOtherBackends string
	LocalFreeSuffix    string

	// Step 4c: API Key
	KeyTitle          string
	KeySub            string
	KeyPlaceholder    string
	KeyWorksWith      string
	KeyEncryptedFmt   string
	KeyEncryptedGen   string
	KeyWhichPrompt    string
	KeyUnknownPrompt  string
	KeySuggestedBadge string
	KeyModelLiveSub   string
	KeyModelLocalSub  string

	// Step 4d: Own Server
	ServerTitle        string
	ServerSub          string
	ServerURLPH        string
	ServerKeyPH        string
	ServerPrivacy      string
	ServerLANWarn      string
	ServerPublicHTTPEr string
	ServerDoneTitle    string
	ServerDoneSub      string
	ServerModelPH      string
	ServerManualToggle string
	ServerNoneTitle    string
	ServerNoneSub      string
	ServerNoneCheck1   string
	ServerNoneCheck2   string
	ServerNoneCheck3   string

	// Step 5: Permissions
	AccessTitle       string
	AccessSub         string
	AccessClickTitle  string
	AccessClickSub    string
	AccessScreenTitle string
	AccessScreenSub   string
	AccessTurnOn      string
	AccessOpenBtn     string
	AccessDragTitle   string
	AccessDragBody    string
	AccessRevealBtn   string
	AccessDoneTitle   string
	AccessDoneSub     string
	LinuxShareTitle   string
	LinuxShareSub     string
	LinuxShareBtn     string

	// Step 6: Shortcut
	ShortcutTitle     string
	ShortcutSubFmt    string
	ShortcutDoneTitle string
	ShortcutDoneSub   string

	// Step 7: Practice coach
	Practice1Title    string
	Practice1Sub      string
	Practice2Title    string
	Practice2Sub      string
	Practice3Title    string
	Practice3Sub      string
	PracticeDone      string
	PracticeTryBtn    string
	PracticeShotLabel string

	// Step 8: Ready
	ReadyTitle         string
	ReadySubFmt        string
	ReadyChipVoice     string
	ReadyChipScreen    string
	ReadyChipTurnOn    string
	ReadyChipVoiceOff  string
	ReadyChipAIOff     string
	ReadyChipScreenOff string
	ServerChipLabel    string
	ReadyOpenAtLogin   string
	ReadyStartBtn      string

	// Localized platform brand labels
	BrandBailian string
	BrandDoubao  string
	BrandZhipu   string
}

func openskyCopyFor(lang Language, goos string) openskySetupCopy {
	t := openskyTermsForOS(goos)
	switch lang {
	case LangZH:
		comp := "这台电脑"
		settings := "系统设置"
		trayDock := "托盘和任务栏"
		if t.OS == "darwin" {
			comp = "这台 Mac"
			trayDock = "菜单栏和程序坞"
		} else if t.OS == "windows" {
			comp = "这台 PC"
			settings = "Windows 设置"
		}
		compPad := comp
		if strings.HasSuffix(comp, "Mac") || strings.HasSuffix(comp, "PC") {
			compPad = comp + " "
		}
		return openskySetupCopy{
			Back: "返回", Continue: "继续", Skip: "跳过", NotNow: "暂不",
			TryAgain: "重试", Cancel: "取消", Resume: "继续下载", Save: "保存", Connect: "连接",

			WelcomeTitle: "用声音操控\n你的电脑",
			WelcomeBody:  "说出来，或者打字。Dive Makeup 看得懂你的屏幕，并帮你完成点击。",
			WelcomeCTA:   "设置 Dive Makeup",
			Task1:        "把我的截图放进一个文件夹",
			Task2:        "打开深色模式",
			Task3:        "我在哪里超预算了？",

			MicTitle:         "让 Dive Makeup 听见你",
			MicBody:          fmt.Sprintf("按下按钮，在系统询问时选择允许。你的语音会在%s上直接转为文字。", compPad),
			MicTurnOn:        "开启麦克风",
			MicSkip:          "先不用语音",
			MicOffTitle:      "麦克风当前已关闭",
			MicOffBody:       fmt.Sprintf("请在%s中为 Dive Makeup 打开麦克风开关。", settings),
			MicOffOpenBtn:    "打开麦克风设置",
			LinuxVoiceTitle:  "语音还需要一步设置",
			LinuxVoiceBody:   "当前 Linux 环境未检测到本地 Whisper 服务。你现在可以直接打字使用。",
			LinuxTypeInstead: "先用打字",

			VoiceTryCardTitle: "你可以这样说",
			VoiceRow1Title:    "“打开深色模式”",
			VoiceRow1Sub:      "不用到处找设置，直接帮你改好。",
			VoiceRow2Title:    "“在哪里打开字幕？”",
			VoiceRow2Sub:      "在屏幕上指给你看。",
			VoiceRow3Title:    "“我在哪里超预算了？”",
			VoiceRow3Sub:      "阅读当前表格并用大白话说明。",
			VoiceRow4Title:    "“把我的截图放进一个文件夹”",
			VoiceRow4Sub:      "整理桌面，移动前会先问你。",
			VoiceRow5Title:    "“用 PDF 里的信息填好这个表单”",
			VoiceRow5Sub:      "从一个窗口复制内容到另一个窗口。",
			VoiceRow6Title:    "“这个报错是什么意思？”",
			VoiceRow6Sub:      "用简单语言解释，并告诉你下一步怎么做。",
			VoiceTryTitle:     "说“向下滚动”",
			VoiceTryBody:      "请说吧，正在聆听。",
			VoiceTrySilent:    "还没有听到声音。请检查麦克风，或先跳过。",
			VoiceHeardBar:     "已向下滚动",
			VoiceHeardTitle:   "它听见你了",
			VoiceHeardBody:    fmt.Sprintf("刚才全程都在%s上完成，没有发送到任何地方。", compPad),
			VoiceTryTapHint:   "点击卡片也可以模拟“向下滚动”。",

			AITitle:         "选择你的 AI",
			AISub:           "它负责阅读屏幕并规划步骤。你可以随时切换。",
			AIDecideLater:   "稍后决定",
			HeroBadge:       "适合大多数人",
			HeroTitle:       "使用 ChatGPT",
			HeroSub:         "直接登录已有账号。请求计入你的订阅额度。",
			LocalCardTitle:  fmt.Sprintf("保存在%s本地", compPad),
			LocalCardSub:    "私密且免费。只需下载一次 1.9 GB。",
			KeyCardTitle:    "使用 API 密钥",
			KeyCardSub:      "支持 OpenAI、Google、OpenRouter、Vercel 等。",
			ServerCardTitle: "连接你自己的服务器",
			ServerCardSub:   "局域网或在线都可以，只要兼容 OpenAI 接口。",

			ChatGPTTitle:      "正在连接 ChatGPT",
			ChatGPTSub:        "请在你自己的浏览器中完成登录，Dive Makeup 不会看到你的密码。",
			ChatGPTStep1:      "添加桌面连接器",
			ChatGPTStep1Sub:   "只读方式接入，不修改系统环境。",
			ChatGPTStep2:      "在浏览器登录",
			ChatGPTStep2Sub:   "在 OpenAI 官方页面完成授权。",
			ChatGPTStep3:      "挑选默认模型",
			ChatGPTStep3Sub:   "自动选择账号中可用且最适合看图的模型。",
			ChatGPTAdded:      "已添加",
			ChatGPTWaiting:    "等待你登录",
			ChatGPTConnected:  "已连接",
			ChatGPTDoneTitle:  "ChatGPT 已连接",
			ChatGPTDoneSub:    "已为你选好可用模型，随时可以开始。",
			ChatGPTSignInBtn:  "在浏览器登录",
			ChatGPTOffTitle:   "登录尚未完成",
			ChatGPTOffBody:    "刚才没有改动任何设置。你可以重试或换一种方式。",
			ChatGPTChooseDiff: "换一种方式",

			LocalTitle:         fmt.Sprintf("在%s上本地运行", compPad),
			LocalSub:           "你的屏幕和语音都会留在这里。下载完成后可离线使用。",
			LocalMemLabel:      "内存充足",
			LocalMemNeeds:      "需要 8 GB",
			LocalDiskLabel:     "存储空间充足",
			LocalDiskNeeds:     "需要 3 GB 可用空间",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "擅长问答与简单操作。更长的任务 ChatGPT 表现更好。",
			LocalDownloadBtn:   "下载",
			LocalContinueBgBtn: "后台下载并继续",
			LocalStoppedTitle:  "下载已暂停",
			LocalStoppedBody:   "已下载的数据已经保留，随时可以接着下载。",
			LocalSpaceTitle:    "可用空间不足",
			LocalSpaceBody:     "请先释放至少 3 GB 空间，再重新检测或换一种方式。",
			LocalCheckAgainBtn: "重新检查",
			LocalOfTotalFmt:    "%.1f / 1.9 GB",
			LocalUseAnotherAI:  "换一种 AI",
			LocalOtherBackends: "连接 Ollama / LM Studio",
			LocalFreeSuffix:    "可用",

			KeyTitle:          "粘贴你的 API 密钥",
			KeySub:            "Dive Makeup 会自动识别服务商并推荐模型。更多选项在设置中。",
			KeyPlaceholder:    "粘贴密钥",
			KeyWorksWith:      "支持这些服务的密钥",
			KeyEncryptedFmt:   fmt.Sprintf("已加密保存在%s。只会发给 %%s，绝不会发给我们。", comp),
			KeyEncryptedGen:   fmt.Sprintf("已加密保存在%s。只会发给对应的服务商，绝不会发给我们。", comp),
			KeyWhichPrompt:    "有几家服务都使用类似前缀的密钥。你的密钥来自哪一家？",
			KeyUnknownPrompt:  "暂未识别这个密钥前缀，请先核对下面支持的服务商。",
			KeySuggestedBadge: "推荐",
			KeyModelLiveSub:   "支持实时对话，你的语音会发送给该服务商。",
			KeyModelLocalSub: fmt.Sprintf("语音留在%s本地转写。", func() string {
				if strings.HasSuffix(comp, "Mac") {
					return comp + " "
				}
				return comp
			}()),

			ServerTitle:        "连接你自己的服务器",
			ServerSub:          "兼容 OpenAI API 的服务都可以，比如 Ollama、LM Studio 或 vLLM。",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "密钥（仅服务器需要时填写）",
			ServerPrivacy:      fmt.Sprintf("屏幕与请求只会发往这个地址。语音留在%s。", comp),
			ServerLANWarn:      "这个局域网地址使用明文 HTTP，请确认你信任当前网络。",
			ServerPublicHTTPEr: "公网地址必须使用 https://，明文 http:// 仅限本机或局域网。",
			ServerDoneTitle:    "服务器已连接",
			ServerDoneSub:      "请选择一个支持看图的模型。",
			ServerModelPH:      "手动输入模型名称",
			ServerManualToggle: "手动填写模型名",
			ServerNoneTitle:    "服务器没有响应",
			ServerNoneSub:      "请先检查这三件事，然后重试。",
			ServerNoneCheck1:   "服务是否已启动，地址和端口是否正确。",
			ServerNoneCheck2:   fmt.Sprintf("%s与服务器是否在同一网络。", compPad),
			ServerNoneCheck3:   "是否需要填写访问密钥。",

			AccessTitle:       "让 Dive Makeup 在屏幕上帮忙",
			AccessSub:         "macOS 需要你开启两项权限。把 Dive Makeup 拖进列表即可完成。",
			AccessClickTitle:  "点击和输入",
			AccessClickSub:    "只在你提出请求时使用",
			AccessScreenTitle: "查看屏幕",
			AccessScreenSub:   "用来找到正确按钮，并检查操作结果",
			AccessTurnOn:      "开启",
			AccessOpenBtn:     fmt.Sprintf("打开%s", settings),
			AccessDragTitle:   "把 Dive Makeup 拖进列表",
			AccessDragBody:    "这会开启“点击和输入”。也可以点列表里的 + 号添加。",
			AccessRevealBtn:   "在访达中显示",
			AccessDoneTitle:   "两项权限都已开启",
			AccessDoneSub:     "你可以随时按 Esc 或点击停止按钮立即停下。",
			LinuxShareTitle:   "共享你的屏幕",
			LinuxShareSub:     "GNOME Wayland 会弹出一个系统对话框，同时覆盖屏幕查看与操作。",
			LinuxShareBtn:     "共享屏幕",

			ShortcutTitle:     "随时随地唤起",
			ShortcutSubFmt:    "同时按下 %s 和 %s。",
			ShortcutDoneTitle: "快捷键已就绪",
			ShortcutDoneSub:   "随时按下它就能打开 Dive Makeup。",

			Practice1Title:    "说“打开深色模式”",
			Practice1Sub:      "这会在你的真实电脑上完成，随时可以改回来。",
			Practice2Title:    "说“怎么把字体调大？”",
			Practice2Sub:      "它会指出正确位置，由你自己来点。",
			Practice3Title:    "说“把我的截图放进一个文件夹”",
			Practice3Sub:      "在移动任何文件之前，它会先征求你的同意。",
			PracticeDone:      "这一步已完成",
			PracticeTryBtn:    "试一下",
			PracticeShotLabel: "截图",

			ReadyTitle:         "Dive Makeup 已准备就绪",
			ReadySubFmt:        fmt.Sprintf("需要时按 %%s 即可打开。它也在你的%s中。", trayDock),
			ReadyChipVoice:     fmt.Sprintf("%s本地语音", compPad),
			ReadyChipScreen:    "屏幕权限",
			ReadyChipTurnOn:    "开启",
			ReadyChipVoiceOff:  "语音：开启",
			ReadyChipAIOff:     "AI：开启",
			ReadyChipScreenOff: "屏幕：开启",
			ServerChipLabel:    "本地服务器",
			ReadyOpenAtLogin:   "登录时自动打开",
			ReadyStartBtn:      "开始使用 Dive Makeup",

			BrandBailian: "百炼 Qwen",
			BrandDoubao:  "豆包",
			BrandZhipu:   "智谱",
		}

	case LangZHTW:
		comp := "這台電腦"
		settings := "系統設定"
		trayDock := "系統匣與工作列"
		if t.OS == "darwin" {
			comp = "這台 Mac"
			trayDock = "選單列與 Dock"
		} else if t.OS == "windows" {
			comp = "這台 PC"
			settings = "Windows 設定"
		}
		return openskySetupCopy{
			Back: "返回", Continue: "繼續", Skip: "略過", NotNow: "暫時不要",
			TryAgain: "重試", Cancel: "取消", Resume: "繼續下載", Save: "儲存", Connect: "連線",

			WelcomeTitle: "用聲音操控\n你的電腦",
			WelcomeBody:  "說出來，或是打字。Dive Makeup 看得懂螢幕並幫你點擊。",
			WelcomeCTA:   "設定 Dive Makeup",
			Task1:        "把我的截圖放進資料夾",
			Task2:        "開啟深色模式",
			Task3:        "我在哪裡超出預算了？",

			MicTitle:         "讓 Dive Makeup 聽見你",
			MicBody:          fmt.Sprintf("按下按鈕，系統詢問時選擇允許。語音會直接在%s轉成文字。", comp),
			MicTurnOn:        "開啟麥克風",
			MicSkip:          "先不使用語音",
			MicOffTitle:      "麥克風目前已關閉",
			MicOffBody:       fmt.Sprintf("請在%s中開啟 Dive Makeup 的麥克風權限。", settings),
			MicOffOpenBtn:    "開啟麥克風設定",
			LinuxVoiceTitle:  "語音還需要一個步驟",
			LinuxVoiceBody:   "目前 Linux 環境找不到本機 Whisper 服務。你現在可以先用打字。",
			LinuxTypeInstead: "先用打字",

			VoiceTryCardTitle: "你可以這樣說",
			VoiceRow1Title:    "「開啟深色模式」",
			VoiceRow1Sub:      "不用四處找設定，直接幫你切換。",
			VoiceRow2Title:    "「在哪裡開啟字幕？」",
			VoiceRow2Sub:      "直接在螢幕上指給你看。",
			VoiceRow3Title:    "「我在哪裡超出預算了？」",
			VoiceRow3Sub:      "閱讀目前的試算表並簡單說明。",
			VoiceRow4Title:    "「把我的截圖放進資料夾」",
			VoiceRow4Sub:      "整理桌面，移動前會先詢問你。",
			VoiceRow5Title:    "「用 PDF 資料填寫這份表單」",
			VoiceRow5Sub:      "從一個視窗把資料帶到另一個視窗。",
			VoiceRow6Title:    "「這個錯誤訊息是什麼意思？」",
			VoiceRow6Sub:      "用白話解釋並告訴你下一步。",
			VoiceTryTitle:     "說「向下捲動」",
			VoiceTryBody:      "請說，正在聆聽。",
			VoiceTrySilent:    "還沒聽到聲音。請檢查麥克風或先略過。",
			VoiceHeardBar:     "已向下捲動",
			VoiceHeardTitle:   "它聽見你了",
			VoiceHeardBody:    fmt.Sprintf("全程都在%s上完成，沒有傳送到任何地方。", comp),
			VoiceTryTapHint:   "點一下卡片也可以模擬「向下捲動」。",

			AITitle:         "選擇你的 AI",
			AISub:           "它會閱讀螢幕並規劃步驟，隨時都可以切換。",
			AIDecideLater:   "稍後決定",
			HeroBadge:       "適合大多數人",
			HeroTitle:       "使用 ChatGPT",
			HeroSub:         "直接登入現有帳號，請求會計入你的方案額度。",
			LocalCardTitle:  fmt.Sprintf("留在%s本機", comp),
			LocalCardSub:    "私密又免費，只需下載一次 1.9 GB。",
			KeyCardTitle:    "使用 API 金鑰",
			KeyCardSub:      "支援 OpenAI、Google、OpenRouter、Vercel 等。",
			ServerCardTitle: "連線至自己的伺服器",
			ServerCardSub:   "區網或線上皆可，只要相容 OpenAI API。",

			ChatGPTTitle:      "正在連線 ChatGPT",
			ChatGPTSub:        "請在你的瀏覽器中完成登入，Dive Makeup 不會看到你的密碼。",
			ChatGPTStep1:      "新增桌面連接器",
			ChatGPTStep1Sub:   "以唯讀方式接入，不更動系統環境。",
			ChatGPTStep2:      "在瀏覽器登入",
			ChatGPTStep2Sub:   "在 OpenAI 官方頁面授權。",
			ChatGPTStep3:      "選擇預設模型",
			ChatGPTStep3Sub:   "自動挑選帳號中最適合看圖的模型。",
			ChatGPTAdded:      "已新增",
			ChatGPTWaiting:    "等待你登入",
			ChatGPTConnected:  "已連線",
			ChatGPTDoneTitle:  "ChatGPT 已連線",
			ChatGPTDoneSub:    "已為你選好可用模型。",
			ChatGPTSignInBtn:  "在瀏覽器登入",
			ChatGPTOffTitle:   "登入尚未完成",
			ChatGPTOffBody:    "剛才沒有更動任何設定，你可以重試或改用其他方式。",
			ChatGPTChooseDiff: "改用其他方式",

			LocalTitle:         fmt.Sprintf("在%s本機運作", comp),
			LocalSub:           "螢幕與語音都留在本機，下載完成後可離線使用。",
			LocalMemLabel:      "記憶體足夠",
			LocalMemNeeds:      "需要 8 GB",
			LocalDiskLabel:     "儲存空間足夠",
			LocalDiskNeeds:     "需要 3 GB 可用空間",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "適合問答與簡單步驟。較長任務 ChatGPT 表現更佳。",
			LocalDownloadBtn:   "下載",
			LocalContinueBgBtn: "背景下載並繼續",
			LocalStoppedTitle:  "下載已暫停",
			LocalStoppedBody:   "已下載的內容已經保留，可以隨時接續。",
			LocalSpaceTitle:    "可用空間不足",
			LocalSpaceBody:     "請先釋出至少 3 GB 空間，再重新檢查或改選其他方式。",
			LocalCheckAgainBtn: "重新檢查",
			LocalOfTotalFmt:    "%.1f / 1.9 GB",
			LocalUseAnotherAI:  "改用其他 AI",
			LocalOtherBackends: "連線 Ollama / LM Studio",
			LocalFreeSuffix:    "可用",

			KeyTitle:          "貼上你的 API 金鑰",
			KeySub:            "Dive Makeup 會自動辨識服務商並建議模型。",
			KeyPlaceholder:    "貼上金鑰",
			KeyWorksWith:      "支援以下服務的金鑰",
			KeyEncryptedFmt:   fmt.Sprintf("已加密儲存在%s，只會傳送給 %%s。", comp),
			KeyEncryptedGen:   fmt.Sprintf("已加密儲存在%s，只會傳送給對應的服務商。", comp),
			KeyWhichPrompt:    "有幾家服務共用類似前綴，這組金鑰屬於哪一家？",
			KeyUnknownPrompt:  "尚未辨識這個金鑰前綴，請確認支援的服務商。",
			KeySuggestedBadge: "建議",
			KeyModelLiveSub:   "支援即時對話，你的語音會傳送給該服務商。",
			KeyModelLocalSub:  fmt.Sprintf("語音留在%s本機轉文字。", comp),

			ServerTitle:        "連線至自己的伺服器",
			ServerSub:          "相容 OpenAI API 的服務都可使用，如 Ollama、LM Studio 或 vLLM。",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "金鑰（僅伺服器需要時填寫）",
			ServerPrivacy:      fmt.Sprintf("螢幕與請求只會傳送至此位址，語音留在%s。", comp),
			ServerLANWarn:      "這個區域網路位址使用明文 HTTP，請確認你信任此網路。",
			ServerPublicHTTPEr: "公開位址必須使用 https://，明文 http:// 僅限本機或區域網路。",
			ServerDoneTitle:    "伺服器已連線",
			ServerDoneSub:      "請選擇一個支援看圖的模型。",
			ServerModelPH:      "手動輸入模型名稱",
			ServerManualToggle: "手動輸入模型",
			ServerNoneTitle:    "伺服器沒有回應",
			ServerNoneSub:      "請檢查這三項設定後重試。",
			ServerNoneCheck1:   "服務是否已啟動，位址與連接埠是否正確。",
			ServerNoneCheck2:   fmt.Sprintf("%s與伺服器是否在同一個網路。", comp),
			ServerNoneCheck3:   "是否需要填寫金鑰。",

			AccessTitle:       "讓 Dive Makeup 在螢幕上協助",
			AccessSub:         "macOS 需要兩項權限。把 Dive Makeup 拖進清單即可完成。",
			AccessClickTitle:  "點擊與輸入",
			AccessClickSub:    "只在你提出要求時使用",
			AccessScreenTitle: "查看螢幕",
			AccessScreenSub:   "用來找到按鈕並確認結果",
			AccessTurnOn:      "開啟",
			AccessOpenBtn:     fmt.Sprintf("開啟%s", settings),
			AccessDragTitle:   "把 Dive Makeup 拖進清單",
			AccessDragBody:    "這會開啟「點擊與輸入」，也能點清單中的 + 按鈕加入。",
			AccessRevealBtn:   "在 Finder 中顯示",
			AccessDoneTitle:   "兩項權限已開啟",
			AccessDoneSub:     "隨時按 Esc 都能立刻停止。",
			LinuxShareTitle:   "分享你的螢幕",
			LinuxShareSub:     "GNOME Wayland 會透過單一對話框開啟螢幕檢視與控制。",
			LinuxShareBtn:     "分享螢幕",

			ShortcutTitle:     "隨時呼叫出來",
			ShortcutSubFmt:    "同時按下 %s 和 %s。",
			ShortcutDoneTitle: "快速鍵已就緒",
			ShortcutDoneSub:   "隨時按下就能開啟 Dive Makeup。",

			Practice1Title:    "說「開啟深色模式」",
			Practice1Sub:      "這會在真實桌面上執行，隨時可以還原。",
			Practice2Title:    "說「怎麼把文字調大？」",
			Practice2Sub:      "它會指出位置，讓你親自點擊。",
			Practice3Title:    "說「把我的截圖放進資料夾」",
			Practice3Sub:      "移動任何檔案前都會先詢問你。",
			PracticeDone:      "這個練習已完成",
			PracticeTryBtn:    "試一下",
			PracticeShotLabel: "截圖",

			ReadyTitle:         "Dive Makeup 已準備就緒",
			ReadySubFmt:        fmt.Sprintf("需要時按下 %%s 即可開啟，也可以從%s找到。", trayDock),
			ReadyChipVoice:     fmt.Sprintf("%s本機語音", comp),
			ReadyChipScreen:    "螢幕權限",
			ReadyChipTurnOn:    "開啟",
			ReadyChipVoiceOff:  "語音：開啟",
			ReadyChipAIOff:     "AI：開啟",
			ReadyChipScreenOff: "螢幕：開啟",
			ServerChipLabel:    "本機伺服器",
			ReadyOpenAtLogin:   "登入時自動開啟",
			ReadyStartBtn:      "開始使用 Dive Makeup",

			BrandBailian: "百煉 Qwen",
			BrandDoubao:  "豆包",
			BrandZhipu:   "智譜",
		}

	case LangKO:
		comp := "이 컴퓨터"
		settings := "시스템 설정"
		trayDock := "트레이 및 작업 표시줄"
		if t.OS == "darwin" {
			comp = "이 Mac"
			trayDock = "메뉴 막대와 Dock"
		} else if t.OS == "windows" {
			comp = "이 PC"
			settings = "Windows 설정"
		}
		return openskySetupCopy{
			Back: "뒤로", Continue: "계속", Skip: "건너뛰기", NotNow: "나중에",
			TryAgain: "다시 시도", Cancel: "취소", Resume: "이어 받기", Save: "저장", Connect: "연결",

			WelcomeTitle: "목소리로 다루는\n내 컴퓨터",
			WelcomeBody:  "말하거나 입력하면 Dive Makeup이 화면을 보고 클릭까지 대신합니다.",
			WelcomeCTA:   "Dive Makeup 설정",
			Task1:        "스크린샷을 폴더에 정리해 줘",
			Task2:        "다크 모드 켜 줘",
			Task3:        "예산을 어디서 초과했어?",

			MicTitle:         "Dive Makeup이 들을 수 있게 하세요",
			MicBody:          fmt.Sprintf("버튼을 누른 뒤 시스템 창에서 허용을 선택하세요. 음성은 %s에서 텍스트로 바뀝니다.", comp),
			MicTurnOn:        "마이크 켜기",
			MicSkip:          "음성 없이 계속",
			MicOffTitle:      "마이크가 꺼져 있습니다",
			MicOffBody:       fmt.Sprintf("%s에서 Dive Makeup 마이크 스위치를 켜 주세요.", settings),
			MicOffOpenBtn:    "마이크 설정 열기",
			LinuxVoiceTitle:  "음성 사용을 위한 추가 설정",
			LinuxVoiceBody:   "이 Linux 환경에서 로컬 Whisper 서비스를 찾지 못했습니다. 지금은 입력으로 사용할 수 있습니다.",
			LinuxTypeInstead: "입력으로 시작",

			VoiceTryCardTitle: "이렇게 말할 수 있어요",
			VoiceRow1Title:    "“다크 모드 켜 줘”",
			VoiceRow1Sub:      "설정을 찾지 않아도 바로 바꿉니다.",
			VoiceRow2Title:    "“자막은 어디서 켜?”",
			VoiceRow2Sub:      "화면에서 위치를 직접 가리켜 줍니다.",
			VoiceRow3Title:    "“예산을 어디서 초과했어?”",
			VoiceRow3Sub:      "열려 있는 표를 읽고 쉽게 설명합니다.",
			VoiceRow4Title:    "“스크린샷을 폴더에 정리해 줘”",
			VoiceRow4Sub:      "파일을 옮기기 전에 먼저 묻습니다.",
			VoiceRow5Title:    "“PDF 내용으로 이 양식을 채워 줘”",
			VoiceRow5Sub:      "다른 창의 내용을 옮겨 입력합니다.",
			VoiceRow6Title:    "“이 오류는 무슨 뜻이야?”",
			VoiceRow6Sub:      "쉬운 말로 설명하고 다음 단계를 알려 줍니다.",
			VoiceTryTitle:     "“아래로 스크롤”이라고 말하세요",
			VoiceTryBody:      "지금 듣고 있습니다.",
			VoiceTrySilent:    "아직 소리가 들리지 않습니다. 마이크를 확인하거나 건너뛰세요.",
			VoiceHeardBar:     "아래로 스크롤됨",
			VoiceHeardTitle:   "잘 들었습니다",
			VoiceHeardBody:    fmt.Sprintf("모든 처리가 %s 안에서만 이루어졌습니다.", comp),
			VoiceTryTapHint:   "카드를 눌러도 스크롤을 시험할 수 있습니다.",

			AITitle:         "AI 선택",
			AISub:           "화면을 읽고 단계를 정리합니다. 언제든 바꿀 수 있습니다.",
			AIDecideLater:   "나중에 결정",
			HeroBadge:       "대부분에게 추천",
			HeroTitle:       "ChatGPT 사용",
			HeroSub:         "기존 계정으로 로그인하세요. 요청은 요금제에 포함됩니다.",
			LocalCardTitle:  fmt.Sprintf("%s에 보관", comp),
			LocalCardSub:    "비공개이며 무료입니다. 1.9 GB 한 번 다운로드.",
			KeyCardTitle:    "API 키 사용",
			KeyCardSub:      "OpenAI, Google, OpenRouter, Vercel 등을 지원합니다.",
			ServerCardTitle: "내 서버 연결",
			ServerCardSub:   "OpenAI 호환이면 네트워크나 온라인 어디든 됩니다.",

			ChatGPTTitle:      "ChatGPT 연결 중",
			ChatGPTSub:        "브라우저에서 로그인하세요. Dive Makeup은 비밀번호를 보지 않습니다.",
			ChatGPTStep1:      "데스크톱 커넥터 추가",
			ChatGPTStep1Sub:   "읽기 전용으로 안전하게 연결합니다.",
			ChatGPTStep2:      "브라우저에서 로그인",
			ChatGPTStep2Sub:   "OpenAI 페이지에서 승인합니다.",
			ChatGPTStep3:      "기본 모델 선택",
			ChatGPTStep3Sub:   "계정에서 가장 적합한 비전 모델을 고릅니다.",
			ChatGPTAdded:      "추가됨",
			ChatGPTWaiting:    "로그인 대기 중",
			ChatGPTConnected:  "연결됨",
			ChatGPTDoneTitle:  "ChatGPT 연결됨",
			ChatGPTDoneSub:    "가장 적합한 모델을 자동으로 선택했습니다.",
			ChatGPTSignInBtn:  "브라우저에서 로그인",
			ChatGPTOffTitle:   "로그인이 완료되지 않았습니다",
			ChatGPTOffBody:    "변경된 내용은 없습니다. 다시 시도하거나 다른 방법을 고르세요.",
			ChatGPTChooseDiff: "다른 방법 선택",

			LocalTitle:         fmt.Sprintf("%s에서 비공개로 실행", comp),
			LocalSub:           "화면과 음성이 이 기기에 머무릅니다. 다운로드 후 오프라인으로 동작합니다.",
			LocalMemLabel:      "메모리 충분",
			LocalMemNeeds:      "8 GB 필요",
			LocalDiskLabel:     "저장 공간 충분",
			LocalDiskNeeds:     "3 GB 여유 필요",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "질문과 간단한 작업에 알맞습니다. 긴 작업은 ChatGPT가 더 잘합니다.",
			LocalDownloadBtn:   "다운로드",
			LocalContinueBgBtn: "다운로드하면서 계속",
			LocalStoppedTitle:  "다운로드가 중지되었습니다",
			LocalStoppedBody:   "이미 받은 부분은 보관되어 이어서 받을 수 있습니다.",
			LocalSpaceTitle:    "저장 공간이 부족합니다",
			LocalSpaceBody:     "최소 3 GB를 비운 뒤 다시 확인하거나 다른 AI를 선택하세요.",
			LocalCheckAgainBtn: "다시 확인",
			LocalOfTotalFmt:    "%.1f / 1.9 GB",
			LocalUseAnotherAI:  "다른 AI 사용",
			LocalOtherBackends: "Ollama / LM Studio 연결",
			LocalFreeSuffix:    "여유",

			KeyTitle:          "API 키 붙여넣기",
			KeySub:            "서비스를 자동으로 알아보고 모델을 추천합니다.",
			KeyPlaceholder:    "키 붙여넣기",
			KeyWorksWith:      "지원하는 서비스",
			KeyEncryptedFmt:   fmt.Sprintf("%s에 암호화되어 저장되며 %%s에만 전송됩니다.", comp),
			KeyEncryptedGen:   fmt.Sprintf("%s에 암호화되어 저장되며 해당 서비스에만 전송됩니다.", comp),
			KeyWhichPrompt:    "여러 서비스가 이 형식을 사용합니다. 어느 서비스의 키인가요?",
			KeyUnknownPrompt:  "키 형식을 알아보지 못했습니다. 지원하는 서비스를 확인하세요.",
			KeySuggestedBadge: "추천",
			KeyModelLiveSub:   "실시간 대화를 지원하며 음성이 해당 서비스로 전송됩니다.",
			KeyModelLocalSub:  fmt.Sprintf("음성은 %s에 남습니다.", comp),

			ServerTitle:        "내 서버 연결",
			ServerSub:          "Ollama, LM Studio, vLLM 같은 OpenAI 호환 서버를 연결합니다.",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "키 (필요한 경우에만 입력)",
			ServerPrivacy:      fmt.Sprintf("화면과 요청은 이 주소로만 전송되며 음성은 %s에 남습니다.", comp),
			ServerLANWarn:      "이 로컬 네트워크 주소는 일반 HTTP를 사용합니다. 신뢰하는 네트워크인지 확인하세요.",
			ServerPublicHTTPEr: "공개 주소는 https://만 허용됩니다. 일반 http://는 로컬 전용입니다.",
			ServerDoneTitle:    "서버에 연결되었습니다",
			ServerDoneSub:      "화면을 읽을 수 있는 모델을 선택하세요.",
			ServerModelPH:      "모델 이름 직접 입력",
			ServerManualToggle: "모델 직접 입력",
			ServerNoneTitle:    "서버가 응답하지 않습니다",
			ServerNoneSub:      "아래 세 가지를 확인한 뒤 다시 시도하세요.",
			ServerNoneCheck1:   "서버가 실행 중이며 주소와 포트가 맞는지 확인하세요.",
			ServerNoneCheck2:   fmt.Sprintf("%s와 서버가 같은 네트워크에 있는지 확인하세요.", comp),
			ServerNoneCheck3:   "인증 키가 필요한지 확인하세요.",

			AccessTitle:       "화면 도움 허용",
			AccessSub:         "macOS에서 두 가지 항목을 켜야 합니다. 목록에 Dive Makeup을 끌어 놓으세요.",
			AccessClickTitle:  "클릭 및 입력",
			AccessClickSub:    "요청했을 때만 사용합니다",
			AccessScreenTitle: "화면 보기",
			AccessScreenSub:   "알맞은 버튼을 찾고 결과를 확인합니다",
			AccessTurnOn:      "켜기",
			AccessOpenBtn:     fmt.Sprintf("%s 열기", settings),
			AccessDragTitle:   "Dive Makeup을 목록으로 끌어 놓으세요",
			AccessDragBody:    "목록의 + 버튼으로 직접 추가할 수도 있습니다.",
			AccessRevealBtn:   "Finder에서 보기",
			AccessDoneTitle:   "모두 켜졌습니다",
			AccessDoneSub:     "언제든 Esc를 눌러 즉시 멈출 수 있습니다.",
			LinuxShareTitle:   "화면 공유",
			LinuxShareSub:     "GNOME Wayland는 한 번의 시스템 창으로 화면과 제어를 허용합니다.",
			LinuxShareBtn:     "화면 공유",

			ShortcutTitle:     "어디서나 불러오기",
			ShortcutSubFmt:    "%s와 %s를 함께 누르세요.",
			ShortcutDoneTitle: "단축키 확인 완료",
			ShortcutDoneSub:   "언제든 눌러 Dive Makeup을 열 수 있습니다.",

			Practice1Title:    "“다크 모드 켜 줘”라고 말하세요",
			Practice1Sub:      "실제 컴퓨터에서 실행되며 쉽게 되돌릴 수 있습니다.",
			Practice2Title:    "“글씨를 크게 하려면 어떻게 해?”",
			Practice2Sub:      "위치를 가리켜 주고 직접 누르게 안내합니다.",
			Practice3Title:    "“스크린샷을 폴더에 정리해 줘”",
			Practice3Sub:      "파일을 옮기기 전에 먼저 확인을 받습니다.",
			PracticeDone:      "이 연습을 마쳤습니다",
			PracticeTryBtn:    "해 보기",
			PracticeShotLabel: "스크린샷",

			ReadyTitle:         "Dive Makeup 준비 완료",
			ReadySubFmt:        fmt.Sprintf("필요할 때 %%s를 누르세요. %s에도 있습니다.", trayDock),
			ReadyChipVoice:     fmt.Sprintf("%s 음성", comp),
			ReadyChipScreen:    "화면 접근",
			ReadyChipTurnOn:    "켜기",
			ReadyChipVoiceOff:  "음성: 켜기",
			ReadyChipAIOff:     "AI: 켜기",
			ReadyChipScreenOff: "화면: 켜기",
			ServerChipLabel:    "로컬 서버",
			ReadyOpenAtLogin:   "로그인 시 열기",
			ReadyStartBtn:      "Dive Makeup 시작하기",

			BrandBailian: "Bailian",
			BrandDoubao:  "Doubao",
			BrandZhipu:   "Zhipu",
		}

	case LangJA:
		comp := "このコンピュータ"
		settings := "システム設定"
		trayDock := "トレイとタスクバー"
		if t.OS == "darwin" {
			comp = "この Mac"
			trayDock = "メニューバーと Dock"
		} else if t.OS == "windows" {
			comp = "この PC"
			settings = "Windows 設定"
		}
		return openskySetupCopy{
			Back: "戻る", Continue: "続ける", Skip: "スキップ", NotNow: "後で",
			TryAgain: "再試行", Cancel: "キャンセル", Resume: "再開", Save: "保存", Connect: "接続",
			WelcomeTitle:      "声で動かす、\nあなたのコンピュータ",
			WelcomeBody:       "話すか入力するだけで、Dive Makeup が画面を見て操作します。",
			WelcomeCTA:        "Dive Makeup を設定",
			Task1:             "スクリーンショットをフォルダにまとめる",
			Task2:             "ダークモードをオンにする",
			Task3:             "どこで予算を超えている？",
			MicTitle:          "Dive Makeup に声を聞かせる",
			MicBody:           fmt.Sprintf("ボタンを押して許可を選ぶと、音声は%s上で文字になります。", comp),
			MicTurnOn:         "マイクをオンにする",
			MicSkip:           "音声なしで続ける",
			MicOffTitle:       "マイクがオフです",
			MicOffBody:        fmt.Sprintf("%sで Dive Makeup のマイクをオンにしてください。", settings),
			MicOffOpenBtn:     "マイク設定を開く",
			LinuxVoiceTitle:   "音声には追加の設定が必要です",
			LinuxVoiceBody:    "この Linux にローカル Whisper が見つかりません。今は入力で使えます。",
			LinuxTypeInstead:  "入力で続ける",
			VoiceTryCardTitle: "話せること",
			VoiceRow1Title:    "「ダークモードをオンにして」", VoiceRow1Sub: "設定を探さずにすぐ切り替えます。",
			VoiceRow2Title: "「字幕はどこでオンにする？」", VoiceRow2Sub: "画面上の場所を指し示します。",
			VoiceRow3Title: "「どこで予算を超えている？」", VoiceRow3Sub: "表示中のシートを読んで説明します。",
			VoiceRow4Title: "「スクリーンショットを整理して」", VoiceRow4Sub: "移動の前に必ず確認します。",
			VoiceRow5Title: "「PDF の内容でフォームを入力」", VoiceRow5Sub: "別のウィンドウから転記します。",
			VoiceRow6Title: "「このエラーの意味は？」", VoiceRow6Sub: "やさしい言葉で次の手順を示します。",
			VoiceTryTitle: "「下にスクロール」と言ってください", VoiceTryBody: "聞いています。",
			VoiceTrySilent: "まだ聞こえていません。マイクを確認するかスキップできます。",
			VoiceHeardBar:  "下にスクロールしました", VoiceHeardTitle: "聞こえました",
			VoiceHeardBody:  fmt.Sprintf("すべて%s内で処理され、外部には送信されていません。", comp),
			VoiceTryTapHint: "カードをクリックしてもスクロールを試せます。",
			AITitle:         "AI を選ぶ", AISub: "画面を読んで手順を考えます。いつでも変更できます。",
			AIDecideLater: "後で決める", HeroBadge: "多くの方におすすめ", HeroTitle: "ChatGPT を使う",
			HeroSub:        "お持ちのアカウントでサインインします。プランの枠を使用します。",
			LocalCardTitle: fmt.Sprintf("%s内で実行", comp), LocalCardSub: "非公開で無料。1.9 GB を 1 回ダウンロード。",
			KeyCardTitle: "API キーを使う", KeyCardSub: "OpenAI、Google、OpenRouter、Vercel などに対応。",
			ServerCardTitle: "自分のサーバーに接続", ServerCardSub: "OpenAI 互換ならローカルでもオンラインでも接続できます。",
			ChatGPTTitle: "ChatGPT に接続中", ChatGPTSub: "ブラウザでサインインします。パスワードは渡りません。",
			ChatGPTStep1: "コネクタを追加", ChatGPTStep1Sub: "読み取り専用で接続します。",
			ChatGPTStep2: "ブラウザでサインイン", ChatGPTStep2Sub: "OpenAI の画面で承認します。",
			ChatGPTStep3: "モデルを選択", ChatGPTStep3Sub: "最適な画像認識モデルを自動で選びます。",
			ChatGPTAdded: "追加済み", ChatGPTWaiting: "サインイン待ち", ChatGPTConnected: "接続済み",
			ChatGPTDoneTitle: "ChatGPT に接続しました", ChatGPTDoneSub: "利用可能なモデルを選択しました。",
			ChatGPTSignInBtn: "ブラウザでサインイン", ChatGPTOffTitle: "サインインが完了しませんでした",
			ChatGPTOffBody: "変更はありません。再試行するか別の方法を選べます。", ChatGPTChooseDiff: "別の方法を選ぶ",
			LocalTitle: fmt.Sprintf("%sで非公開に実行", comp), LocalSub: "画面と音声はこの端末に留まります。ダウンロード後はオフラインで動きます。",
			LocalMemLabel: "十分なメモリ", LocalMemNeeds: "8 GB 必要", LocalDiskLabel: "十分な空き容量", LocalDiskNeeds: "3 GB 以上必要",
			LocalModelTitle: "Qwen3-VL 2B", LocalModelSub: "質問や簡単な操作に向いています。",
			LocalDownloadBtn: "ダウンロード", LocalContinueBgBtn: "ダウンロードしながら続ける",
			LocalStoppedTitle: "ダウンロードが一時停止中", LocalStoppedBody: "途中までのデータは保持されています。",
			LocalSpaceTitle: "空き容量が足りません", LocalSpaceBody: "3 GB 以上空けて再確認するか、別の AI を選んでください。",
			LocalCheckAgainBtn: "再確認", LocalOfTotalFmt: "%.1f / 1.9 GB", LocalUseAnotherAI: "別の AI を使う",
			LocalOtherBackends: "Ollama / LM Studio に接続", LocalFreeSuffix: "空き",
			KeyTitle: "API キーを貼り付け", KeySub: "サービスを自動判別し、モデルを提案します。",
			KeyPlaceholder: "キーを貼り付け", KeyWorksWith: "対応サービス",
			KeyEncryptedFmt:  fmt.Sprintf("%sに暗号化して保存し、%%s にだけ送信します。", comp),
			KeyEncryptedGen:  fmt.Sprintf("%sに暗号化して保存し、該当サービスにだけ送信します。", comp),
			KeyWhichPrompt:   "複数のサービスで使われる形式です。どれを選びますか。",
			KeyUnknownPrompt: "キーの形式を判別できませんでした。", KeySuggestedBadge: "おすすめ",
			KeyModelLiveSub:  "リアルタイム会話に対応し、音声は提供元へ送信されます。",
			KeyModelLocalSub: fmt.Sprintf("音声は%s内で文字起こしされます。", comp),
			ServerTitle:      "自分のサーバーに接続", ServerSub: "Ollama、LM Studio、vLLM など OpenAI 互換 API に対応します。",
			ServerURLPH: "http://192.168.1.20:11434/v1", ServerKeyPH: "キー（必要な場合のみ）",
			ServerPrivacy:      fmt.Sprintf("画面とリクエストはこの住所にのみ送信されます。音声は%sに留まります。", comp),
			ServerLANWarn:      "このローカルアドレスは平文 HTTP です。信頼できるネットワークか確認してください。",
			ServerPublicHTTPEr: "公開アドレスには https:// が必要です。",
			ServerDoneTitle:    "サーバーに接続しました", ServerDoneSub: "画像認識できるモデルを選んでください。",
			ServerModelPH: "モデル名を入力", ServerManualToggle: "モデル名を手動入力",
			ServerNoneTitle: "サーバーから応答がありません", ServerNoneSub: "次の 3 点を確認して再試行してください。",
			ServerNoneCheck1: "サーバーが起動しており URL とポートが正しいか。",
			ServerNoneCheck2: fmt.Sprintf("%sと同じネットワークにあるか。", comp),
			ServerNoneCheck3: "認証キーが必要かどうか。",
			AccessTitle:      "画面での操作を許可", AccessSub: "macOS では 2 つの項目をオンにします。一覧に Dive Makeup をドラッグしてください。",
			AccessClickTitle: "クリックと入力", AccessClickSub: "頼まれたときだけ使用します",
			AccessScreenTitle: "画面の表示", AccessScreenSub: "ボタンを探して結果を確認します",
			AccessTurnOn: "オンにする", AccessOpenBtn: fmt.Sprintf("%sを開く", settings),
			AccessDragTitle: "Dive Makeup を一覧へドラッグ", AccessDragBody: "一覧の + ボタンでも追加できます。",
			AccessRevealBtn: "Finder で表示", AccessDoneTitle: "両方オンになりました",
			AccessDoneSub:   "いつでも Esc で即座に停止できます。",
			LinuxShareTitle: "画面を共有", LinuxShareSub: "GNOME Wayland では 1 つのダイアログで許可します。",
			LinuxShareBtn: "画面を共有",
			ShortcutTitle: "どこからでも呼び出す", ShortcutSubFmt: "%s と %s を同時に押します。",
			ShortcutDoneTitle: "ショートカットの準備完了", ShortcutDoneSub: "いつでも押して開けます。",
			Practice1Title: "「ダークモードをオンにして」と言う", Practice1Sub: "実際の画面で動き、いつでも元に戻せます。",
			Practice2Title: "「文字を大きくするには？」と聞く", Practice2Sub: "場所を指し示すので自分でクリックできます。",
			Practice3Title: "「スクリーンショットをフォルダに入れて」", Practice3Sub: "移動する前に必ず確認します。",
			PracticeDone: "この練習は完了です", PracticeTryBtn: "試す", PracticeShotLabel: "画像",
			ReadyTitle:     "Dive Makeup の準備ができました",
			ReadySubFmt:    fmt.Sprintf("必要なときに %%s を押してください。%sにもあります。", trayDock),
			ReadyChipVoice: fmt.Sprintf("%s上の音声", comp), ReadyChipScreen: "画面アクセス",
			ReadyChipTurnOn: "オンにする", ReadyChipVoiceOff: "音声: オンにする",
			ReadyChipAIOff: "AI: オンにする", ReadyChipScreenOff: "画面: オンにする",
			ServerChipLabel: "ローカルサーバー", ReadyOpenAtLogin: "ログイン時に開く",
			ReadyStartBtn: "Dive Makeup を使う",

			BrandBailian: "Bailian",
			BrandDoubao:  "Doubao",
			BrandZhipu:   "Zhipu",
		}

	case LangDE:
		return openskyCopyLatin(t, "de")
	case LangES:
		return openskyCopyLatin(t, "es")
	case LangFR:
		return openskyCopyLatin(t, "fr")
	default:
		return openskyCopyLatin(t, "en")
	}
}

func openskyCopyLatin(t openskyPlatformTerms, code string) openskySetupCopy {
	en := openskySetupCopy{
		Back: "Back", Continue: "Continue", Skip: "Skip", NotNow: "Not now",
		TryAgain: "Try again", Cancel: "Cancel", Resume: "Resume", Save: "Save", Connect: "Connect",

		WelcomeTitle: "Your computer,\nby voice",
		WelcomeBody:  "Say what you want, or type it. Dive Makeup sees your screen and does the clicking.",
		WelcomeCTA:   "Set up Dive Makeup",
		Task1:        "Put my screenshots in a folder",
		Task2:        "Turn on dark mode",
		Task3:        "Where did I go over budget?",

		MicTitle:         "Let Dive Makeup hear you",
		MicBody:          fmt.Sprintf("Press the button, then choose Allow when your system asks. Your speech turns into text right on %s.", t.Computer),
		MicTurnOn:        "Turn on microphone",
		MicSkip:          "Continue without voice",
		MicOffTitle:      "Microphone is off",
		MicOffBody:       fmt.Sprintf("Turn on the microphone switch for Dive Makeup in %s.", t.SettingsApp),
		MicOffOpenBtn:    fmt.Sprintf("Open %s", t.SettingsApp),
		LinuxVoiceTitle:  "Voice needs one extra step",
		LinuxVoiceBody:   "Local Whisper is not running on this Linux desktop yet. You can type for now.",
		LinuxTypeInstead: "Type for now",

		VoiceTryCardTitle: "Things you can say",
		VoiceRow1Title:    "“Turn on dark mode”",
		VoiceRow1Sub:      "Changes a setting without the hunt.",
		VoiceRow2Title:    "“Where do I turn on captions?”",
		VoiceRow2Sub:      "Points to it on your screen.",
		VoiceRow3Title:    "“Where did I go over budget?”",
		VoiceRow3Sub:      "Reads the sheet in front of you and explains it.",
		VoiceRow4Title:    "“Put my screenshots in a folder”",
		VoiceRow4Sub:      "Tidies up, and checks before it moves anything.",
		VoiceRow5Title:    "“Fill in this form from the PDF”",
		VoiceRow5Sub:      "Copies details from one window to another.",
		VoiceRow6Title:    "“What does this error mean?”",
		VoiceRow6Sub:      "Tells you in plain words, and what to do next.",
		VoiceTryTitle:     "Say “Scroll down”",
		VoiceTryBody:      "Go ahead. It’s listening.",
		VoiceTrySilent:    "Not hearing you yet. Check your microphone, or skip for now.",
		VoiceHeardBar:     "Scrolled down",
		VoiceHeardTitle:   "It heard you",
		VoiceHeardBody:    fmt.Sprintf("That ran entirely on %s. Nothing was sent anywhere.", t.Computer),
		VoiceTryTapHint:   "Select the card to try scrolling too.",

		AITitle:         "Choose your AI",
		AISub:           "It reads your screen and works out the steps. You can switch any time.",
		AIDecideLater:   "Decide later",
		HeroBadge:       "Best for most people",
		HeroTitle:       "Use ChatGPT",
		HeroSub:         "Sign in with the account you have. Requests count toward your plan.",
		LocalCardTitle:  fmt.Sprintf("Keep it on %s", t.Computer),
		LocalCardSub:    "Private and free. One 1.9 GB download.",
		KeyCardTitle:    "Use an API key",
		KeyCardSub:      "OpenAI, Google, OpenRouter, Vercel and more.",
		ServerCardTitle: "Connect your own server",
		ServerCardSub:   "On your network or online, if it’s OpenAI compatible.",

		ChatGPTTitle:      "Connecting ChatGPT",
		ChatGPTSub:        "Sign in on OpenAI’s own page in your browser. Dive Makeup never sees your password.",
		ChatGPTStep1:      "Add desktop connector",
		ChatGPTStep1Sub:   "Read-only bridge for desktop steps.",
		ChatGPTStep2:      "Sign in in browser",
		ChatGPTStep2Sub:   "OpenAI opens in your default browser.",
		ChatGPTStep3:      "Pick default model",
		ChatGPTStep3Sub:   "Chooses the best vision model on your account.",
		ChatGPTAdded:      "Added",
		ChatGPTWaiting:    "Waiting for you",
		ChatGPTConnected:  "Connected",
		ChatGPTDoneTitle:  "ChatGPT is connected",
		ChatGPTDoneSub:    "Best available vision model selected for your account.",
		ChatGPTSignInBtn:  "Sign in in browser",
		ChatGPTOffTitle:   "Sign-in was closed",
		ChatGPTOffBody:    "Nothing changed. Try again or choose another way.",
		ChatGPTChooseDiff: "Choose another way",

		LocalTitle:         fmt.Sprintf("Private on %s", t.Computer),
		LocalSub:           "Your screen and voice stay here. Works offline once downloaded.",
		LocalMemLabel:      "Enough memory",
		LocalMemNeeds:      "Needs 8 GB",
		LocalDiskLabel:     "Enough storage",
		LocalDiskNeeds:     "Needs 3 GB free",
		LocalModelTitle:    "Qwen3-VL 2B",
		LocalModelSub:      "Good at questions and simple steps. ChatGPT does better at longer tasks.",
		LocalDownloadBtn:   "Download",
		LocalContinueBgBtn: "Continue while it downloads",
		LocalStoppedTitle:  "Download stopped",
		LocalStoppedBody:   "What you already downloaded is kept so you can resume.",
		LocalSpaceTitle:    "Not enough space",
		LocalSpaceBody:     "Free at least 3 GB, then check again or choose another way.",
		LocalCheckAgainBtn: "Check again",
		LocalOfTotalFmt:    "%.1f of 1.9 GB",
		LocalUseAnotherAI:  "Use another AI",
		LocalOtherBackends: "Connect Ollama / LM Studio",
		LocalFreeSuffix:    "free",

		KeyTitle:          "Paste your API key",
		KeySub:            "Dive Makeup works out who it’s from and suggests a model. You’ll find more in Settings.",
		KeyPlaceholder:    "Paste a key",
		KeyWorksWith:      "Works with keys from",
		KeyEncryptedFmt:   fmt.Sprintf("Encrypted on %s. Only ever sent to %%s, never to us.", t.Computer),
		KeyEncryptedGen:   fmt.Sprintf("Encrypted on %s. Only ever sent to the service it belongs to, never to us.", t.Computer),
		KeyWhichPrompt:    "A few services use keys like this. Which one is yours from?",
		KeyUnknownPrompt:  "That key prefix wasn’t recognized. Check the supported services below.",
		KeySuggestedBadge: "Suggested",
		KeyModelLiveSub:   "Follows along live. Your voice goes to this service.",
		KeyModelLocalSub:  fmt.Sprintf("Your voice stays on %s.", t.Computer),

		ServerTitle:        "Connect your own server",
		ServerSub:          "Anything that speaks the OpenAI API works, like Ollama, LM Studio or vLLM.",
		ServerURLPH:        "http://192.168.1.20:11434/v1",
		ServerKeyPH:        "Key, only if your server needs one",
		ServerPrivacy:      fmt.Sprintf("Your screen and requests go only to this address. Voice stays on %s.", t.Computer),
		ServerLANWarn:      "This local network address uses plain HTTP. Make sure you trust this network.",
		ServerPublicHTTPEr: "Public addresses must use https://. Plain http:// is only for local or private network hosts.",
		ServerDoneTitle:    "Server connected",
		ServerDoneSub:      "Choose a model that can read screenshots.",
		ServerModelPH:      "Type a model name",
		ServerManualToggle: "Type the model name",
		ServerNoneTitle:    "No answer from server",
		ServerNoneSub:      "Check these three things and try again.",
		ServerNoneCheck1:   "Make sure the server is running and the port matches.",
		ServerNoneCheck2:   fmt.Sprintf("Confirm %s can reach this network address.", t.Computer),
		ServerNoneCheck3:   "Add an API key if the server requires one.",

		AccessTitle:       "Let Dive Makeup help on screen",
		AccessSub:         "macOS asks you to allow two things. Drag Dive Makeup into each list and you’re done.",
		AccessClickTitle:  "Click and type",
		AccessClickSub:    "Only when you ask for something",
		AccessScreenTitle: "See your screen",
		AccessScreenSub:   "To find the right button, and to check its work",
		AccessTurnOn:      "Turn on",
		AccessOpenBtn:     fmt.Sprintf("Open %s", t.SettingsApp),
		AccessDragTitle:   "Drag Dive Makeup into the list",
		AccessDragBody:    "This turns on “Click and type”. You can also press the + button.",
		AccessRevealBtn:   "Show in Finder",
		AccessDoneTitle:   "Both permissions are on",
		AccessDoneSub:     "Press Esc any time to stop immediately.",
		LinuxShareTitle:   "Share your screen",
		LinuxShareSub:     "GNOME Wayland opens one system dialog for both screen view and control.",
		LinuxShareBtn:     "Share screen",

		ShortcutTitle:     "Call it from anywhere",
		ShortcutSubFmt:    "Press %s and %s together.",
		ShortcutDoneTitle: "Shortcut ready",
		ShortcutDoneSub:   "Press it any time to open Dive Makeup.",

		Practice1Title:    "Say “Turn on dark mode”",
		Practice1Sub:      "This one happens on your real computer, and it’s easy to undo.",
		Practice2Title:    "Say “How do I make text bigger?”",
		Practice2Sub:      "It points to the right place and lets you click.",
		Practice3Title:    "Say “Put my screenshots in a folder”",
		Practice3Sub:      "It checks with you before it moves anything.",
		PracticeDone:      "That step is done",
		PracticeTryBtn:    "Try it",
		PracticeShotLabel: "Screenshot",

		ReadyTitle:         "Dive Makeup is ready",
		ReadySubFmt:        fmt.Sprintf("Press %%s whenever you need it. It’s also in your %s.", t.TrayAndDock),
		ReadyChipVoice:     fmt.Sprintf("Voice on %s", t.Computer),
		ReadyChipScreen:    "Screen access",
		ReadyChipTurnOn:    "Turn on",
		ReadyChipVoiceOff:  "Voice: Turn on",
		ReadyChipAIOff:     "AI: Turn on",
		ReadyChipScreenOff: "Screen: Turn on",
		ServerChipLabel:    "Local server",
		ReadyOpenAtLogin:   "Open at login",
		ReadyStartBtn:      "Start using Dive Makeup",

		BrandBailian: "Bailian",
		BrandDoubao:  "Doubao",
		BrandZhipu:   "Zhipu",
	}

	switch code {
	case "de":
		comp := "diesem Computer"
		settings := t.SettingsApp
		trayDock := "Taskleiste und Infobereich"
		switch t.OS {
		case "darwin":
			comp = "diesem Mac"
			trayDock = "Menüleiste und Dock"
		case "windows":
			comp = "diesem PC"
		}
		return openskySetupCopy{
			Back: "Zurück", Continue: "Weiter", Skip: "Überspringen", NotNow: "Nicht jetzt",
			TryAgain: "Erneut versuchen", Cancel: "Abbrechen", Resume: "Fortsetzen", Save: "Speichern", Connect: "Verbinden",

			WelcomeTitle: "Dein Computer,\nper Sprache",
			WelcomeBody:  "Sag, was du brauchst, oder tippe es. Dive Makeup sieht deinen Bildschirm und klickt für dich.",
			WelcomeCTA:   "Dive Makeup einrichten",
			Task1:        "Meine Screenshots in einen Ordner legen",
			Task2:        "Dunkelmodus einschalten",
			Task3:        "Wo habe ich mein Budget überschritten?",

			MicTitle:         "Dive Makeup zuhören lassen",
			MicBody:          fmt.Sprintf("Drücke den Knopf und wähle bei Nachfrage Erlauben. Deine Sprache wird direkt auf %s in Text umgewandelt.", comp),
			MicTurnOn:        "Mikrofon einschalten",
			MicSkip:          "Ohne Sprache fortfahren",
			MicOffTitle:      "Mikrofon ist aus",
			MicOffBody:       fmt.Sprintf("Schalte das Mikrofon für Dive Makeup in %s ein.", settings),
			MicOffOpenBtn:    fmt.Sprintf("%s öffnen", settings),
			LinuxVoiceTitle:  "Sprache braucht einen Schritt mehr",
			LinuxVoiceBody:   "Lokales Whisper läuft auf diesem Linux-System noch nicht. Du kannst vorerst tippen.",
			LinuxTypeInstead: "Vorerst tippen",

			VoiceTryCardTitle: "Das kannst du sagen",
			VoiceRow1Title:    "„Dunkelmodus einschalten“",
			VoiceRow1Sub:      "Ändert eine Einstellung ohne langes Suchen.",
			VoiceRow2Title:    "„Wo schalte ich Untertitel ein?“",
			VoiceRow2Sub:      "Zeigt es dir direkt auf dem Bildschirm.",
			VoiceRow3Title:    "„Wo habe ich mein Budget überschritten?“",
			VoiceRow3Sub:      "Liest die Tabelle vor dir und erklärt sie.",
			VoiceRow4Title:    "„Meine Screenshots in einen Ordner legen“",
			VoiceRow4Sub:      "Räumt auf und fragt vorher nach.",
			VoiceRow5Title:    "„Dieses Formular aus dem PDF ausfüllen“",
			VoiceRow5Sub:      "Überträgt Angaben von einem Fenster ins andere.",
			VoiceRow6Title:    "„Was bedeutet dieser Fehler?“",
			VoiceRow6Sub:      "Erklärt es einfach und zeigt den nächsten Schritt.",
			VoiceTryTitle:     "Sag „Nach unten scrollen“",
			VoiceTryBody:      "Nur zu, Dive Makeup hört zu.",
			VoiceTrySilent:    "Noch nichts gehört. Prüfe dein Mikrofon oder überspringe vorerst.",
			VoiceHeardBar:     "Nach unten gescrollt",
			VoiceHeardTitle:   "Verstanden",
			VoiceHeardBody:    fmt.Sprintf("Das lief vollständig auf %s. Nichts wurde irgendwohin gesendet.", comp),
			VoiceTryTapHint:   "Wähle die Karte aus, um das Scrollen zu testen.",

			AITitle:         "Wähle deine KI",
			AISub:           "Sie liest deinen Bildschirm und plant die Schritte. Du kannst jederzeit wechseln.",
			AIDecideLater:   "Später entscheiden",
			HeroBadge:       "Empfohlen",
			HeroTitle:       "ChatGPT nutzen",
			HeroSub:         "Melde dich mit deinem bestehenden Konto an. Anfragen zählen zu deinem Tarif.",
			LocalCardTitle:  fmt.Sprintf("Auf %s behalten", comp),
			LocalCardSub:    "Privat und kostenlos. Einmaliger Download mit 1,9 GB.",
			KeyCardTitle:    "API-Schlüssel nutzen",
			KeyCardSub:      "OpenAI, Google, OpenRouter, Vercel und mehr.",
			ServerCardTitle: "Eigenen Server verbinden",
			ServerCardSub:   "Im lokalen Netzwerk oder online, sofern OpenAI-kompatibel.",

			ChatGPTTitle:      "ChatGPT wird verbunden",
			ChatGPTSub:        "Melde dich auf der offiziellen OpenAI-Seite im Browser an. Dive Makeup sieht dein Passwort nie.",
			ChatGPTStep1:      "Desktop-Connector hinzufügen",
			ChatGPTStep1Sub:   "Schreibgeschützte Verbindung für Desktop-Schritte.",
			ChatGPTStep2:      "Im Browser anmelden",
			ChatGPTStep2Sub:   "OpenAI öffnet sich in deinem Standardbrowser.",
			ChatGPTStep3:      "Standardmodell wählen",
			ChatGPTStep3Sub:   "Wählt das beste Bildmodell deines Kontos.",
			ChatGPTAdded:      "Hinzugefügt",
			ChatGPTWaiting:    "Warte auf dich",
			ChatGPTConnected:  "Verbunden",
			ChatGPTDoneTitle:  "ChatGPT ist verbunden",
			ChatGPTDoneSub:    "Das beste verfügbare Bildmodell wurde für dein Konto gewählt.",
			ChatGPTSignInBtn:  "Im Browser anmelden",
			ChatGPTOffTitle:   "Anmeldung wurde geschlossen",
			ChatGPTOffBody:    "Nichts wurde geändert. Versuche es erneut oder wähle einen anderen Weg.",
			ChatGPTChooseDiff: "Anderen Weg wählen",

			LocalTitle:         fmt.Sprintf("Privat auf %s", comp),
			LocalSub:           "Bildschirm und Sprache bleiben hier. Läuft nach dem Download offline.",
			LocalMemLabel:      "Genug Arbeitsspeicher",
			LocalMemNeeds:      "Benötigt 8 GB",
			LocalDiskLabel:     "Genug Speicherplatz",
			LocalDiskNeeds:     "Benötigt 3 GB frei",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "Gut für Fragen und einfache Schritte. Längere Aufgaben meistert ChatGPT besser.",
			LocalDownloadBtn:   "Herunterladen",
			LocalContinueBgBtn: "Während des Downloads fortfahren",
			LocalStoppedTitle:  "Download angehalten",
			LocalStoppedBody:   "Bereits geladene Daten bleiben erhalten, sodass du fortsetzen kannst.",
			LocalSpaceTitle:    "Nicht genug Speicherplatz",
			LocalSpaceBody:     "Gib mindestens 3 GB frei und prüfe erneut oder wähle einen anderen Weg.",
			LocalCheckAgainBtn: "Erneut prüfen",
			LocalOfTotalFmt:    "%.1f von 1,9 GB",
			LocalUseAnotherAI:  "Andere KI nutzen",
			LocalOtherBackends: "Ollama / LM Studio verbinden",
			LocalFreeSuffix:    "frei",

			KeyTitle:          "API-Schlüssel einfügen",
			KeySub:            "Dive Makeup erkennt den Anbieter und schlägt ein Modell vor. Mehr findest du in den Einstellungen.",
			KeyPlaceholder:    "Schlüssel einfügen",
			KeyWorksWith:      "Funktioniert mit Schlüsseln von",
			KeyEncryptedFmt:   fmt.Sprintf("Verschlüsselt auf %s gespeichert. Wird nur an %%s gesendet, nie an uns.", comp),
			KeyEncryptedGen:   fmt.Sprintf("Verschlüsselt auf %s gespeichert. Wird nur an den zugehörigen Dienst gesendet, nie an uns.", comp),
			KeyWhichPrompt:    "Mehrere Dienste nutzen solche Schlüssel. Von welchem stammt deiner?",
			KeyUnknownPrompt:  "Dieses Schlüsselpräfix wurde nicht erkannt. Prüfe die unterstützten Dienste unten.",
			KeySuggestedBadge: "Empfohlen",
			KeyModelLiveSub:   "Folgt live mit. Deine Sprache wird an diesen Dienst gesendet.",
			KeyModelLocalSub:  fmt.Sprintf("Deine Sprache bleibt auf %s.", comp),

			ServerTitle:        "Eigenen Server verbinden",
			ServerSub:          "Alles mit OpenAI-API funktioniert, etwa Ollama, LM Studio oder vLLM.",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "Schlüssel, nur falls dein Server einen braucht",
			ServerPrivacy:      fmt.Sprintf("Bildschirm und Anfragen gehen nur an diese Adresse. Sprache bleibt auf %s.", comp),
			ServerLANWarn:      "Diese lokale Adresse nutzt unverschlüsseltes HTTP. Prüfe, ob du diesem Netzwerk vertraust.",
			ServerPublicHTTPEr: "Öffentliche Adressen müssen https:// nutzen. Reines http:// ist nur lokal oder im privaten Netz erlaubt.",
			ServerDoneTitle:    "Server verbunden",
			ServerDoneSub:      "Wähle ein Modell, das Screenshots lesen kann.",
			ServerModelPH:      "Modellnamen eingeben",
			ServerManualToggle: "Modellnamen eingeben",
			ServerNoneTitle:    "Keine Antwort vom Server",
			ServerNoneSub:      "Prüfe diese drei Punkte und versuche es erneut.",
			ServerNoneCheck1:   "Prüfe, ob der Server läuft und der Port stimmt.",
			ServerNoneCheck2:   fmt.Sprintf("Bestätige, dass %s diese Netzwerkadresse erreicht.", comp),
			ServerNoneCheck3:   "Füge einen API-Schlüssel hinzu, falls der Server einen verlangt.",

			AccessTitle:       "Hilfe auf dem Bildschirm",
			AccessSub:         "macOS bittet um zwei Freigaben. Ziehe Dive Makeup in beide Listen und du bist fertig.",
			AccessClickTitle:  "Klicken und tippen",
			AccessClickSub:    "Nur wenn du um etwas bittest",
			AccessScreenTitle: "Bildschirm sehen",
			AccessScreenSub:   "Um die richtige Taste zu finden und das Ergebnis zu prüfen",
			AccessTurnOn:      "Einschalten",
			AccessOpenBtn:     fmt.Sprintf("%s öffnen", settings),
			AccessDragTitle:   "Ziehe Dive Makeup in die Liste",
			AccessDragBody:    "Damit wird „Klicken und tippen“ aktiviert. Du kannst auch auf + klicken.",
			AccessRevealBtn:   "Im Finder zeigen",
			AccessDoneTitle:   "Beide Freigaben sind aktiv",
			AccessDoneSub:     "Drücke jederzeit Esc, um sofort zu stoppen.",
			LinuxShareTitle:   "Bildschirm teilen",
			LinuxShareSub:     "GNOME Wayland öffnet einen Dialog für Bildschirmansicht und Steuerung.",
			LinuxShareBtn:     "Bildschirm teilen",

			ShortcutTitle:     "Überall aufrufen",
			ShortcutSubFmt:    "Drücke %s und %s zusammen.",
			ShortcutDoneTitle: "Tastenkürzel bereit",
			ShortcutDoneSub:   "Drücke es jederzeit, um Dive Makeup zu öffnen.",

			Practice1Title:    "Sag „Dunkelmodus einschalten“",
			Practice1Sub:      "Das passiert auf deinem echten Computer und lässt sich leicht rückgängig machen.",
			Practice2Title:    "Sag „Wie mache ich Text größer?“",
			Practice2Sub:      "Es zeigt auf die richtige Stelle und lässt dich klicken.",
			Practice3Title:    "Sag „Meine Screenshots in einen Ordner legen“",
			Practice3Sub:      "Es fragt dich, bevor etwas verschoben wird.",
			PracticeDone:      "Dieser Schritt ist erledigt",
			PracticeTryBtn:    "Ausprobieren",
			PracticeShotLabel: "Bild",

			ReadyTitle:         "Dive Makeup ist bereit",
			ReadySubFmt:        fmt.Sprintf("Drücke %%s, wann immer du es brauchst. Es liegt auch in %s.", trayDock),
			ReadyChipVoice:     fmt.Sprintf("Sprache auf %s", comp),
			ReadyChipScreen:    "Bildschirmzugriff",
			ReadyChipTurnOn:    "Einschalten",
			ReadyChipVoiceOff:  "Sprache: Einschalten",
			ReadyChipAIOff:     "KI: Einschalten",
			ReadyChipScreenOff: "Bildschirm: Einschalten",
			ServerChipLabel:    "Lokaler Server",
			ReadyOpenAtLogin:   "Bei Anmeldung öffnen",
			ReadyStartBtn:      "Dive Makeup starten",

			BrandBailian: "Bailian",
			BrandDoubao:  "Doubao",
			BrandZhipu:   "Zhipu",
		}
	case "es":
		comp := "este equipo"
		settings := t.SettingsApp
		trayDock := "la bandeja y la barra de tareas"
		switch t.OS {
		case "darwin":
			comp = "este Mac"
			trayDock = "la barra de menús y el Dock"
		case "windows":
			comp = "este PC"
		}
		return openskySetupCopy{
			Back: "Atrás", Continue: "Continuar", Skip: "Omitir", NotNow: "Ahora no",
			TryAgain: "Reintentar", Cancel: "Cancelar", Resume: "Reanudar", Save: "Guardar", Connect: "Conectar",

			WelcomeTitle: "Tu equipo,\npor voz",
			WelcomeBody:  "Di lo que necesitas o escríbelo. Dive Makeup ve tu pantalla y hace clic por ti.",
			WelcomeCTA:   "Configurar Dive Makeup",
			Task1:        "Pon mis capturas en una carpeta",
			Task2:        "Activa el modo oscuro",
			Task3:        "¿Dónde me pasé del presupuesto?",

			MicTitle:         "Deja que Dive Makeup te escuche",
			MicBody:          fmt.Sprintf("Pulsa el botón y elige Permitir cuando el sistema lo pida. Tu voz se convierte en texto en %s.", comp),
			MicTurnOn:        "Activar micrófono",
			MicSkip:          "Continuar sin voz",
			MicOffTitle:      "El micrófono está desactivado",
			MicOffBody:       fmt.Sprintf("Activa el interruptor del micrófono para Dive Makeup en %s.", settings),
			MicOffOpenBtn:    fmt.Sprintf("Abrir %s", settings),
			LinuxVoiceTitle:  "La voz necesita un paso adicional",
			LinuxVoiceBody:   "Whisper local aún no se ejecuta en este escritorio Linux. Por ahora puedes escribir.",
			LinuxTypeInstead: "Escribir por ahora",

			VoiceTryCardTitle: "Cosas que puedes decir",
			VoiceRow1Title:    "“Activa el modo oscuro”",
			VoiceRow1Sub:      "Cambia un ajuste sin buscarlo.",
			VoiceRow2Title:    "“¿Dónde activo los subtítulos?”",
			VoiceRow2Sub:      "Te lo señala directamente en la pantalla.",
			VoiceRow3Title:    "“¿Dónde me pasé del presupuesto?”",
			VoiceRow3Sub:      "Lee la hoja que tienes abierta y te la explica.",
			VoiceRow4Title:    "“Pon mis capturas en una carpeta”",
			VoiceRow4Sub:      "Ordena y pregunta antes de mover nada.",
			VoiceRow5Title:    "“Rellena este formulario desde el PDF”",
			VoiceRow5Sub:      "Copia datos de una ventana a otra.",
			VoiceRow6Title:    "“¿Qué significa este error?”",
			VoiceRow6Sub:      "Te lo explica con palabras sencillas y qué hacer luego.",
			VoiceTryTitle:     "Di “Bajar”",
			VoiceTryBody:      "Adelante, te está escuchando.",
			VoiceTrySilent:    "Aún no te oye. Revisa tu micrófono u omite por ahora.",
			VoiceHeardBar:     "Desplazado hacia abajo",
			VoiceHeardTitle:   "Te ha escuchado",
			VoiceHeardBody:    fmt.Sprintf("Todo ocurrió en %s. No se envió nada a ningún sitio.", comp),
			VoiceTryTapHint:   "Selecciona la tarjeta para probar el desplazamiento.",

			AITitle:         "Elige tu IA",
			AISub:           "Lee tu pantalla y prepara los pasos. Puedes cambiar cuando quieras.",
			AIDecideLater:   "Decidir luego",
			HeroBadge:       "Ideal para la mayoría",
			HeroTitle:       "Usar ChatGPT",
			HeroSub:         "Inicia sesión con tu cuenta actual. Las solicitudes cuentan en tu plan.",
			LocalCardTitle:  fmt.Sprintf("Mantener en %s", comp),
			LocalCardSub:    "Privado y gratuito. Una sola descarga de 1,9 GB.",
			KeyCardTitle:    "Usar clave de API",
			KeyCardSub:      "OpenAI, Google, OpenRouter, Vercel y más.",
			ServerCardTitle: "Conectar tu servidor",
			ServerCardSub:   "En tu red o en línea, si es compatible con OpenAI.",

			ChatGPTTitle:      "Conectando ChatGPT",
			ChatGPTSub:        "Inicia sesión en la página oficial de OpenAI en tu navegador. Dive Makeup nunca ve tu contraseña.",
			ChatGPTStep1:      "Añadir conector de escritorio",
			ChatGPTStep1Sub:   "Puente de solo lectura para pasos en el escritorio.",
			ChatGPTStep2:      "Iniciar sesión en el navegador",
			ChatGPTStep2Sub:   "OpenAI se abre en tu navegador predeterminado.",
			ChatGPTStep3:      "Elegir modelo predeterminado",
			ChatGPTStep3Sub:   "Elige el mejor modelo de visión de tu cuenta.",
			ChatGPTAdded:      "Añadido",
			ChatGPTWaiting:    "Esperándote",
			ChatGPTConnected:  "Conectado",
			ChatGPTDoneTitle:  "ChatGPT está conectado",
			ChatGPTDoneSub:    "Se eligió el mejor modelo de visión disponible para tu cuenta.",
			ChatGPTSignInBtn:  "Iniciar sesión en el navegador",
			ChatGPTOffTitle:   "Se cerró el inicio de sesión",
			ChatGPTOffBody:    "No cambió nada. Reintenta o elige otra opción.",
			ChatGPTChooseDiff: "Elegir otra opción",

			LocalTitle:         fmt.Sprintf("Privado en %s", comp),
			LocalSub:           "Tu pantalla y tu voz se quedan aquí. Funciona sin conexión tras descargarse.",
			LocalMemLabel:      "Memoria suficiente",
			LocalMemNeeds:      "Necesita 8 GB",
			LocalDiskLabel:     "Espacio suficiente",
			LocalDiskNeeds:     "Necesita 3 GB libres",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "Útil para preguntas y pasos simples. ChatGPT rinde mejor en tareas largas.",
			LocalDownloadBtn:   "Descargar",
			LocalContinueBgBtn: "Continuar mientras descarga",
			LocalStoppedTitle:  "Descarga detenida",
			LocalStoppedBody:   "Lo que ya se descargó se guarda para poder reanudar.",
			LocalSpaceTitle:    "No hay suficiente espacio",
			LocalSpaceBody:     "Libera al menos 3 GB y vuelve a comprobar o elige otra opción.",
			LocalCheckAgainBtn: "Comprobar de nuevo",
			LocalOfTotalFmt:    "%.1f de 1,9 GB",
			LocalUseAnotherAI:  "Usar otra IA",
			LocalOtherBackends: "Conectar Ollama / LM Studio",
			LocalFreeSuffix:    "libres",

			KeyTitle:          "Pega tu clave de API",
			KeySub:            "Dive Makeup detecta el proveedor y sugiere un modelo. Encontrarás más en Ajustes.",
			KeyPlaceholder:    "Pega una clave",
			KeyWorksWith:      "Funciona con claves de",
			KeyEncryptedFmt:   fmt.Sprintf("Cifrada en %s. Solo se envía a %%s, nunca a nosotros.", comp),
			KeyEncryptedGen:   fmt.Sprintf("Cifrada en %s. Solo se envía al servicio correspondiente, nunca a nosotros.", comp),
			KeyWhichPrompt:    "Varios servicios usan claves como esta. ¿De cuál es la tuya?",
			KeyUnknownPrompt:  "No se reconoció ese prefijo de clave. Revisa los servicios compatibles abajo.",
			KeySuggestedBadge: "Sugerido",
			KeyModelLiveSub:   "Sigue la conversación en directo. Tu voz se envía a este servicio.",
			KeyModelLocalSub:  fmt.Sprintf("Tu voz se queda en %s.", comp),

			ServerTitle:        "Conectar tu servidor",
			ServerSub:          "Cualquier servidor compatible con la API de OpenAI sirve, como Ollama, LM Studio o vLLM.",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "Clave, solo si tu servidor la requiere",
			ServerPrivacy:      fmt.Sprintf("Tu pantalla y tus solicitudes van solo a esta dirección. La voz se queda en %s.", comp),
			ServerLANWarn:      "Esta dirección de red local usa HTTP sin cifrar. Asegúrate de confiar en esta red.",
			ServerPublicHTTPEr: "Las direcciones públicas deben usar https://. http:// solo se permite en hosts locales o privados.",
			ServerDoneTitle:    "Servidor conectado",
			ServerDoneSub:      "Elige un modelo que pueda leer capturas de pantalla.",
			ServerModelPH:      "Escribe un nombre de modelo",
			ServerManualToggle: "Escribir el nombre del modelo",
			ServerNoneTitle:    "Sin respuesta del servidor",
			ServerNoneSub:      "Revisa estas tres cosas y vuelve a intentarlo.",
			ServerNoneCheck1:   "Asegúrate de que el servidor esté activo y el puerto coincida.",
			ServerNoneCheck2:   fmt.Sprintf("Confirma que %s pueda alcanzar esta dirección de red.", comp),
			ServerNoneCheck3:   "Añade una clave de API si el servidor la exige.",

			AccessTitle:       "Permite ayuda en pantalla",
			AccessSub:         "macOS pide activar dos permisos. Arrastra Dive Makeup a cada lista y listo.",
			AccessClickTitle:  "Hacer clic y escribir",
			AccessClickSub:    "Solo cuando pides algo",
			AccessScreenTitle: "Ver tu pantalla",
			AccessScreenSub:   "Para encontrar el botón correcto y comprobar su trabajo",
			AccessTurnOn:      "Activar",
			AccessOpenBtn:     fmt.Sprintf("Abrir %s", settings),
			AccessDragTitle:   "Arrastra Dive Makeup a la lista",
			AccessDragBody:    "Esto activa “Hacer clic y escribir”. También puedes pulsar el botón +.",
			AccessRevealBtn:   "Mostrar en el Finder",
			AccessDoneTitle:   "Ambos permisos están activos",
			AccessDoneSub:     "Pulsa Esc en cualquier momento para detenerlo al instante.",
			LinuxShareTitle:   "Compartir tu pantalla",
			LinuxShareSub:     "GNOME Wayland abre un solo diálogo del sistema para ver y controlar la pantalla.",
			LinuxShareBtn:     "Compartir pantalla",

			ShortcutTitle:     "Ábrelo desde cualquier sitio",
			ShortcutSubFmt:    "Pulsa %s y %s a la vez.",
			ShortcutDoneTitle: "Atajo listo",
			ShortcutDoneSub:   "Púlsalo en cualquier momento para abrir Dive Makeup.",

			Practice1Title:    "Di “Activa el modo oscuro”",
			Practice1Sub:      "Esto ocurre en tu equipo real y es fácil de deshacer.",
			Practice2Title:    "Di “¿Cómo agrando el texto?”",
			Practice2Sub:      "Te señala el lugar correcto y te deja hacer clic.",
			Practice3Title:    "Di “Pon mis capturas en una carpeta”",
			Practice3Sub:      "Te pregunta antes de mover nada.",
			PracticeDone:      "Este paso está hecho",
			PracticeTryBtn:    "Probar",
			PracticeShotLabel: "Captura",

			ReadyTitle:         "Dive Makeup está listo",
			ReadySubFmt:        fmt.Sprintf("Pulsa %%s cuando lo necesites. También está en %s.", trayDock),
			ReadyChipVoice:     fmt.Sprintf("Voz en %s", comp),
			ReadyChipScreen:    "Acceso a pantalla",
			ReadyChipTurnOn:    "Activar",
			ReadyChipVoiceOff:  "Voz: Activar",
			ReadyChipAIOff:     "IA: Activar",
			ReadyChipScreenOff: "Pantalla: Activar",
			ServerChipLabel:    "Servidor local",
			ReadyOpenAtLogin:   "Abrir al iniciar sesión",
			ReadyStartBtn:      "Empezar a usar Dive Makeup",

			BrandBailian: "Bailian",
			BrandDoubao:  "Doubao",
			BrandZhipu:   "Zhipu",
		}
	case "fr":
		comp := "cet ordinateur"
		settings := t.SettingsApp
		trayDock := "la zone de notification et la barre des tâches"
		switch t.OS {
		case "darwin":
			comp = "ce Mac"
			trayDock = "la barre des menus et le Dock"
		case "windows":
			comp = "ce PC"
		}
		return openskySetupCopy{
			Back: "Retour", Continue: "Continuer", Skip: "Passer", NotNow: "Plus tard",
			TryAgain: "Réessayer", Cancel: "Annuler", Resume: "Reprendre", Save: "Enregistrer", Connect: "Connecter",

			WelcomeTitle: "Votre ordinateur,\nà la voix",
			WelcomeBody:  "Dites ce que vous voulez ou tapez-le. Dive Makeup voit votre écran et clique pour vous.",
			WelcomeCTA:   "Configurer Dive Makeup",
			Task1:        "Mettre mes captures dans un dossier",
			Task2:        "Activer le mode sombre",
			Task3:        "Où ai-je dépassé le budget ?",

			MicTitle:         "Laisser Dive Makeup vous entendre",
			MicBody:          fmt.Sprintf("Appuyez sur le bouton puis choisissez Autoriser lorsque le système le demande. Votre voix est transcrite sur %s.", comp),
			MicTurnOn:        "Activer le microphone",
			MicSkip:          "Continuer sans voix",
			MicOffTitle:      "Le microphone est désactivé",
			MicOffBody:       fmt.Sprintf("Activez le microphone pour Dive Makeup dans %s.", settings),
			MicOffOpenBtn:    fmt.Sprintf("Ouvrir %s", settings),
			LinuxVoiceTitle:  "La voix nécessite une étape de plus",
			LinuxVoiceBody:   "Whisper local ne tourne pas encore sur ce bureau Linux. Vous pouvez taper pour l’instant.",
			LinuxTypeInstead: "Taper pour l’instant",

			VoiceTryCardTitle: "Ce que vous pouvez dire",
			VoiceRow1Title:    "« Activer le mode sombre »",
			VoiceRow1Sub:      "Change un réglage sans le chercher.",
			VoiceRow2Title:    "« Où activer les sous-titres ? »",
			VoiceRow2Sub:      "Vous le montre directement à l’écran.",
			VoiceRow3Title:    "« Où ai-je dépassé le budget ? »",
			VoiceRow3Sub:      "Lit le tableau affiché et vous l’explique.",
			VoiceRow4Title:    "« Mettre mes captures dans un dossier »",
			VoiceRow4Sub:      "Range vos fichiers et vérifie avant de déplacer.",
			VoiceRow5Title:    "« Remplir ce formulaire depuis le PDF »",
			VoiceRow5Sub:      "Copie les informations d’une fenêtre à l’autre.",
			VoiceRow6Title:    "« Que signifie cette erreur ? »",
			VoiceRow6Sub:      "L’explique simplement et indique la suite.",
			VoiceTryTitle:     "Dites « Faire défiler »",
			VoiceTryBody:      "Allez-y, Dive Makeup écoute.",
			VoiceTrySilent:    "Pas encore entendu. Vérifiez votre micro ou passez pour l’instant.",
			VoiceHeardBar:     "Défilement effectué",
			VoiceHeardTitle:   "C’est entendu",
			VoiceHeardBody:    fmt.Sprintf("Tout s’est exécuté sur %s. Rien n’a été envoyé.", comp),
			VoiceTryTapHint:   "Sélectionnez la carte pour tester le défilement.",

			AITitle:         "Choisissez votre IA",
			AISub:           "Elle lit votre écran et prépare les étapes. Vous pouvez changer à tout moment.",
			AIDecideLater:   "Décider plus tard",
			HeroBadge:       "Recommandé",
			HeroTitle:       "Utiliser ChatGPT",
			HeroSub:         "Connectez-vous avec votre compte existant. Les requêtes comptent dans votre forfait.",
			LocalCardTitle:  fmt.Sprintf("Garder sur %s", comp),
			LocalCardSub:    "Privé et gratuit. Un seul téléchargement de 1,9 Go.",
			KeyCardTitle:    "Utiliser une clé API",
			KeyCardSub:      "OpenAI, Google, OpenRouter, Vercel et plus.",
			ServerCardTitle: "Connecter votre serveur",
			ServerCardSub:   "Sur votre réseau ou en ligne, compatible OpenAI.",

			ChatGPTTitle:      "Connexion à ChatGPT",
			ChatGPTSub:        "Connectez-vous sur la page officielle d’OpenAI dans votre navigateur. Dive Makeup ne voit jamais votre mot de passe.",
			ChatGPTStep1:      "Ajouter le connecteur bureau",
			ChatGPTStep1Sub:   "Pont en lecture seule pour les actions bureau.",
			ChatGPTStep2:      "Se connecter dans le navigateur",
			ChatGPTStep2Sub:   "OpenAI s’ouvre dans votre navigateur par défaut.",
			ChatGPTStep3:      "Choisir le modèle par défaut",
			ChatGPTStep3Sub:   "Sélectionne le meilleur modèle vision de votre compte.",
			ChatGPTAdded:      "Ajouté",
			ChatGPTWaiting:    "En attente",
			ChatGPTConnected:  "Connecté",
			ChatGPTDoneTitle:  "ChatGPT est connecté",
			ChatGPTDoneSub:    "Le meilleur modèle vision disponible a été sélectionné.",
			ChatGPTSignInBtn:  "Se connecter dans le navigateur",
			ChatGPTOffTitle:   "La connexion a été fermée",
			ChatGPTOffBody:    "Rien n’a changé. Réessayez ou choisissez une autre méthode.",
			ChatGPTChooseDiff: "Choisir une autre méthode",

			LocalTitle:         fmt.Sprintf("Privé sur %s", comp),
			LocalSub:           "Votre écran et votre voix restent ici. Fonctionne hors ligne après téléchargement.",
			LocalMemLabel:      "Mémoire suffisante",
			LocalMemNeeds:      "8 Go requis",
			LocalDiskLabel:     "Espace suffisant",
			LocalDiskNeeds:     "3 Go libres requis",
			LocalModelTitle:    "Qwen3-VL 2B",
			LocalModelSub:      "Idéal pour les questions et étapes simples. ChatGPT gère mieux les tâches longues.",
			LocalDownloadBtn:   "Télécharger",
			LocalContinueBgBtn: "Continuer pendant le téléchargement",
			LocalStoppedTitle:  "Téléchargement interrompu",
			LocalStoppedBody:   "Les données déjà téléchargées sont conservées pour reprendre.",
			LocalSpaceTitle:    "Espace insuffisant",
			LocalSpaceBody:     "Libérez au moins 3 Go, puis vérifiez à nouveau ou choisissez une autre option.",
			LocalCheckAgainBtn: "Vérifier à nouveau",
			LocalOfTotalFmt:    "%.1f sur 1,9 Go",
			LocalUseAnotherAI:  "Utiliser une autre IA",
			LocalOtherBackends: "Connecter Ollama / LM Studio",
			LocalFreeSuffix:    "libres",

			KeyTitle:          "Collez votre clé API",
			KeySub:            "Dive Makeup identifie le fournisseur et propose un modèle. Plus d’options dans Réglages.",
			KeyPlaceholder:    "Coller une clé",
			KeyWorksWith:      "Compatible avec les clés de",
			KeyEncryptedFmt:   fmt.Sprintf("Chiffrée sur %s. Envoyée uniquement à %%s, jamais à nous.", comp),
			KeyEncryptedGen:   fmt.Sprintf("Chiffrée sur %s. Envoyée uniquement au service concerné, jamais à nous.", comp),
			KeyWhichPrompt:    "Plusieurs services utilisent ce format. De lequel vient votre clé ?",
			KeyUnknownPrompt:  "Ce préfixe de clé n’a pas été reconnu. Vérifiez les services compatibles ci-dessous.",
			KeySuggestedBadge: "Suggéré",
			KeyModelLiveSub:   "Suit en direct. Votre voix est envoyée à ce service.",
			KeyModelLocalSub:  fmt.Sprintf("Votre voix reste sur %s.", comp),

			ServerTitle:        "Connecter votre serveur",
			ServerSub:          "Tout service compatible API OpenAI fonctionne, comme Ollama, LM Studio ou vLLM.",
			ServerURLPH:        "http://192.168.1.20:11434/v1",
			ServerKeyPH:        "Clé, seulement si votre serveur en demande une",
			ServerPrivacy:      fmt.Sprintf("Votre écran et vos requêtes vont uniquement à cette adresse. La voix reste sur %s.", comp),
			ServerLANWarn:      "Cette adresse locale utilise HTTP en clair. Assurez-vous de faire confiance à ce réseau.",
			ServerPublicHTTPEr: "Les adresses publiques doivent utiliser https://. http:// est réservé aux réseaux locaux ou privés.",
			ServerDoneTitle:    "Serveur connecté",
			ServerDoneSub:      "Choisissez un modèle capable de lire des captures d’écran.",
			ServerModelPH:      "Saisir un nom de modèle",
			ServerManualToggle: "Saisir le nom du modèle",
			ServerNoneTitle:    "Aucune réponse du serveur",
			ServerNoneSub:      "Vérifiez ces trois points puis réessayez.",
			ServerNoneCheck1:   "Assurez-vous que le serveur fonctionne et que le port correspond.",
			ServerNoneCheck2:   fmt.Sprintf("Confirmez que %s peut joindre cette adresse.", comp),
			ServerNoneCheck3:   "Ajoutez une clé API si le serveur l’exige.",

			AccessTitle:       "Autoriser l’aide à l’écran",
			AccessSub:         "macOS demande deux autorisations. Glissez Dive Makeup dans chaque liste.",
			AccessClickTitle:  "Cliquer et saisir",
			AccessClickSub:    "Uniquement quand vous demandez quelque chose",
			AccessScreenTitle: "Voir votre écran",
			AccessScreenSub:   "Pour trouver le bon bouton et vérifier le résultat",
			AccessTurnOn:      "Activer",
			AccessOpenBtn:     fmt.Sprintf("Ouvrir %s", settings),
			AccessDragTitle:   "Glissez Dive Makeup dans la liste",
			AccessDragBody:    "Cela active « Cliquer et saisir ». Vous pouvez aussi utiliser le bouton +.",
			AccessRevealBtn:   "Afficher dans le Finder",
			AccessDoneTitle:   "Les deux autorisations sont actives",
			AccessDoneSub:     "Appuyez sur Échap à tout moment pour arrêter immédiatement.",
			LinuxShareTitle:   "Partager votre écran",
			LinuxShareSub:     "GNOME Wayland ouvre une seule boîte de dialogue pour la vue et le contrôle.",
			LinuxShareBtn:     "Partager l’écran",

			ShortcutTitle:     "L’appeler partout",
			ShortcutSubFmt:    "Appuyez sur %s et %s ensemble.",
			ShortcutDoneTitle: "Raccourci prêt",
			ShortcutDoneSub:   "Appuyez dessus à tout moment pour ouvrir Dive Makeup.",

			Practice1Title:    "Dites « Activer le mode sombre »",
			Practice1Sub:      "Cela se produit sur votre ordinateur réel et se réinitialise facilement.",
			Practice2Title:    "Dites « Comment agrandir le texte ? »",
			Practice2Sub:      "Il indique le bon endroit et vous laisse cliquer.",
			Practice3Title:    "Dites « Mettre mes captures dans un dossier »",
			Practice3Sub:      "Il vous demande avant de déplacer quoi que ce soit.",
			PracticeDone:      "Cette étape est terminée",
			PracticeTryBtn:    "Essayer",
			PracticeShotLabel: "Capture",

			ReadyTitle:         "Dive Makeup est prêt",
			ReadySubFmt:        fmt.Sprintf("Appuyez sur %%s dès que vous en avez besoin. Il est aussi dans %s.", trayDock),
			ReadyChipVoice:     fmt.Sprintf("Voix sur %s", comp),
			ReadyChipScreen:    "Accès à l’écran",
			ReadyChipTurnOn:    "Activer",
			ReadyChipVoiceOff:  "Voix : Activer",
			ReadyChipAIOff:     "IA : Activer",
			ReadyChipScreenOff: "Écran : Activer",
			ServerChipLabel:    "Serveur local",
			ReadyOpenAtLogin:   "Ouvrir à la connexion",
			ReadyStartBtn:      "Commencer avec Dive Makeup",

			BrandBailian: "Bailian",
			BrandDoubao:  "Doubao",
			BrandZhipu:   "Zhipu",
		}
	}
	return en
}

// formatOSVoiceLocalSummary formats the Voice summary row with clean ASCII/CJK spacing (e.g. "在这台 Mac 上本地转写").
func formatOSVoiceLocalSummary(_ Language, oc osBarCopy, compTerm string) string {
	if strings.HasSuffix(compTerm, "Mac") &&
		(strings.Contains(oc.VoiceLocalFmt, "上本地") || strings.Contains(oc.VoiceLocalFmt, "上本機")) {
		compTerm += " "
	}
	return fmt.Sprintf(oc.VoiceLocalFmt, compTerm)
}

// localizedProviderDisplayName returns a friendly localized display name instead of raw config enum IDs.
func localizedProviderDisplayName(lang Language, cfg config.Config) string {
	if cfg.Planner.CLIBridge == config.CLIBridgeCodex {
		return "ChatGPT"
	}
	if cfg.Planner.CLIBridge.IsEnabled() {
		return string(cfg.Planner.CLIBridge)
	}
	oc := openskyCopyFor(lang, "")
	switch cfg.Provider.Active {
	case config.ProviderOpenAI:
		return "OpenAI"
	case config.ProviderGemini:
		return "Google Gemini"
	case config.ProviderQwen:
		return oc.BrandBailian
	case config.ProviderDoubao:
		return oc.BrandDoubao
	case config.ProviderCustom:
		low := strings.ToLower(cfg.Provider.CustomBaseURL)
		switch {
		case strings.Contains(low, "openrouter.ai"):
			return "OpenRouter"
		case strings.Contains(low, "deepseek.com"):
			return "DeepSeek"
		case strings.Contains(low, "ai-gateway.vercel.sh"):
			return "Vercel AI Gateway"
		default:
			return oc.ServerChipLabel
		}
	case config.ProviderMock:
		return osCopyFor(lang).AINotConnected
	default:
		if cfg.Provider.Active != "" {
			return keyProviderLabel(config.PlatformID(cfg.Provider.Active), lang)
		}
		return osCopyFor(lang).AINotConnected
	}
}

// localizedProviderPrivacyNotice returns a localized data-flow privacy notice for API key providers
// across all 8 supported concrete languages (zero hardcoded English leakage in non-EN UI).
func localizedProviderPrivacyNotice(lang Language, provider config.PlatformID, ambiguous bool) string {
	if ambiguous {
		switch lang {
		case LangZH:
			return "有几家服务商的密钥都以 sk- 开头，请选择签发该密钥的服务商。"
		case LangZHTW:
			return "有幾家服務商的金鑰皆以 sk- 開頭，請選擇核發該金鑰的服務商。"
		case LangJA:
			return "いくつかのサービスが sk- で始まるキーを使用しています。発行元を選択してください。"
		case LangKO:
			return "여러 서비스가 sk-로 시작하는 키를 사용합니다. 발급한 서비스를 선택하세요."
		case LangDE:
			return "Mehrere Dienste verwenden Schlüssel mit sk-. Bitte wähle den Anbieter aus."
		case LangES:
			return "Varios servicios usan claves que empiezan por sk-. Elige qué servicio la emitió."
		case LangFR:
			return "Plusieurs services utilisent des clés commençant par sk-. Choisissez le fournisseur."
		default:
			return "Several services use keys starting with sk-. Choose which service issued this key."
		}
	}
	switch provider {
	case config.PlatformGemini:
		switch lang {
		case LangZH:
			return "提问时，你的语音和屏幕画面会发送给 Google。"
		case LangZHTW:
			return "提問時，你的語音與螢幕畫面會傳送給 Google。"
		case LangJA:
			return "質問すると、音声と画面が Google に送信されます。"
		case LangKO:
			return "질문할 때 음성과 화면이 Google로 전송됩니다."
		case LangDE:
			return "Bei Fragen werden Sprache und Bildschirm an Google gesendet."
		case LangES:
			return "Tu voz y pantalla se envían a Google cuando preguntas."
		case LangFR:
			return "Votre voix et votre écran sont envoyés à Google lors d’une question."
		default:
			return "Your voice and screen go to Google when you ask a question."
		}
	case config.PlatformOpenRouter:
		switch lang {
		case LangZH:
			return "请求会经由 OpenRouter 转发给所选模型服务商。"
		case LangZHTW:
			return "請求會經由 OpenRouter 轉發給所選模型服務商。"
		case LangJA:
			return "リクエストは OpenRouter 経由で選択したモデル提供元に送信されます。"
		case LangKO:
			return "요청은 OpenRouter를 거쳐 선택한 모델 제공업체로 전달됩니다."
		case LangDE:
			return "Anfragen laufen über OpenRouter an den gewählten Modellanbieter."
		case LangES:
			return "Las solicitudes pasan por OpenRouter hacia el proveedor del modelo elegido."
		case LangFR:
			return "Les requêtes transitent par OpenRouter vers le fournisseur du modèle choisi."
		default:
			return "Requests go through OpenRouter to the selected model provider."
		}
	case config.PlatformVercel:
		switch lang {
		case LangZH:
			return "请求会经由 Vercel AI Gateway 转发给所选模型服务商。"
		case LangZHTW:
			return "請求會經由 Vercel AI Gateway 轉發給所選模型服務商。"
		case LangJA:
			return "リクエストは Vercel AI Gateway 経由で選択したモデル提供元に送信されます。"
		case LangKO:
			return "요청은 Vercel AI Gateway를 거쳐 선택한 모델 제공업체로 전달됩니다."
		case LangDE:
			return "Anfragen laufen über Vercel AI Gateway an den gewählten Modellanbieter."
		case LangES:
			return "Las solicitudes pasan por Vercel AI Gateway hacia el proveedor elegido."
		case LangFR:
			return "Les requêtes transitent par Vercel AI Gateway vers le fournisseur choisi."
		default:
			return "Requests go through Vercel AI Gateway to the selected model provider."
		}
	case config.PlatformOpenAI:
		switch lang {
		case LangZH:
			return "请求会发送给 OpenAI。除非开启实时对话，否则语音留在本机。"
		case LangZHTW:
			return "請求會傳送給 OpenAI。除非開啟即時對話，否則語音留在本機。"
		case LangJA:
			return "リクエストは OpenAI に送信されます。ライブ会話がオフの間、音声はこの端末に残ります。"
		case LangKO:
			return "요청은 OpenAI로 전송됩니다. 실시간 대화가 꺼져 있으면 음성은 이 기기에 남습니다."
		case LangDE:
			return "Anfragen gehen an OpenAI. Sprache bleibt lokal, sofern Live-Gespräch aus ist."
		case LangES:
			return "Las solicitudes van a OpenAI. La voz permanece en este equipo salvo en conversación en vivo."
		case LangFR:
			return "Les requêtes vont à OpenAI. La voix reste locale sauf si la conversation en direct est active."
		default:
			return "Requests go to OpenAI. Speech stays on this computer unless live conversation is on."
		}
	case config.PlatformDoubao:
		switch lang {
		case LangZH:
			return "请求会发送给火山引擎。"
		case LangZHTW:
			return "請求會傳送給火山引擎。"
		case LangJA:
			return "リクエストは Volcengine に送信されます。"
		case LangKO:
			return "요청은 Volcengine으로 전송됩니다."
		case LangDE:
			return "Anfragen werden an Volcengine gesendet."
		case LangES:
			return "Las solicitudes se envían a Volcengine."
		case LangFR:
			return "Les requêtes sont envoyées à Volcengine."
		default:
			return "Requests go to Volcengine."
		}
	case config.PlatformBailian:
		switch lang {
		case LangZH:
			return "检测到 Coding Plan 密钥（sk-sp-）。Realtime 实时语音需使用标准百炼密钥。"
		case LangZHTW:
			return "偵測到 Coding Plan 金鑰（sk-sp-）。Realtime 即時語音需使用標準百煉金鑰。"
		case LangJA:
			return "Coding Plan キー（sk-sp-）を検出しました。Realtime には標準の Bailian キーが必要です。"
		case LangKO:
			return "Coding Plan 키(sk-sp-)가 감지되었습니다. Realtime에는 표준 Bailian 키가 필요합니다."
		case LangDE:
			return "Coding-Plan-Schlüssel (sk-sp-) erkannt. Für Realtime ist ein Standard-Bailian-Schlüssel nötig."
		case LangES:
			return "Se detectó una clave Coding Plan (sk-sp-). Realtime requiere una clave Bailian estándar."
		case LangFR:
			return "Clé Coding Plan (sk-sp-) détectée. Realtime nécessite une clé Bailian standard."
		default:
			return "Coding Plan key detected (sk-sp-). Standard Bailian keys are required for Realtime."
		}
	default:
		return ""
	}
}
