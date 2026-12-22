package ui

import "fmt"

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
	ReadyTitle       string
	ReadySubFmt      string
	ReadyChipVoice   string
	ReadyChipScreen  string
	ReadyChipTurnOn  string
	ReadyOpenAtLogin string
	ReadyStartBtn    string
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
			MicBody:          fmt.Sprintf("按下按钮，在系统询问时选择允许。你的语音会在%s上直接转为文字。", comp),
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
			VoiceHeardBody:    fmt.Sprintf("刚才全程都在%s上完成，没有发送到任何地方。", comp),
			VoiceTryTapHint:   "点击卡片也可以模拟“向下滚动”。",

			AITitle:         "选择你的 AI",
			AISub:           "它负责阅读屏幕并规划步骤。你可以随时切换。",
			AIDecideLater:   "稍后决定",
			HeroBadge:       "适合大多数人",
			HeroTitle:       "使用 ChatGPT",
			HeroSub:         "直接登录已有账号。请求计入你的订阅额度。",
			LocalCardTitle:  fmt.Sprintf("保存在%s本地", comp),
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

			LocalTitle:         fmt.Sprintf("在%s上本地运行", comp),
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
			KeyModelLocalSub:  fmt.Sprintf("语音留在%s本地转写。", comp),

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
			ServerNoneCheck2:   fmt.Sprintf("%s与服务器是否在同一网络。", comp),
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

			ReadyTitle:       "Dive Makeup 已准备就绪",
			ReadySubFmt:      fmt.Sprintf("需要时按 %%s 即可打开。它也在你的%s中。", trayDock),
			ReadyChipVoice:   fmt.Sprintf("%s本地语音", comp),
			ReadyChipScreen:  "屏幕权限",
			ReadyChipTurnOn:  "开启",
			ReadyOpenAtLogin: "登录时自动打开",
			ReadyStartBtn:    "开始使用 Dive Makeup",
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

			ReadyTitle:       "Dive Makeup 已準備就緒",
			ReadySubFmt:      fmt.Sprintf("需要時按下 %%s 即可開啟，也可以從%s找到。", trayDock),
			ReadyChipVoice:   fmt.Sprintf("%s本機語音", comp),
			ReadyChipScreen:  "螢幕權限",
			ReadyChipTurnOn:  "開啟",
			ReadyOpenAtLogin: "登入時自動開啟",
			ReadyStartBtn:    "開始使用 Dive Makeup",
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

			ReadyTitle:       "Dive Makeup 준비 완료",
			ReadySubFmt:      fmt.Sprintf("필요할 때 %%s를 누르세요. %s에도 있습니다.", trayDock),
			ReadyChipVoice:   fmt.Sprintf("%s 음성", comp),
			ReadyChipScreen:  "화면 접근",
			ReadyChipTurnOn:  "켜기",
			ReadyOpenAtLogin: "로그인 시 열기",
			ReadyStartBtn:    "Dive Makeup 시작하기",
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
			ReadyChipTurnOn: "オンにする", ReadyOpenAtLogin: "ログイン時に開く",
			ReadyStartBtn: "Dive Makeup を使う",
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

		ReadyTitle:       "Dive Makeup is ready",
		ReadySubFmt:      fmt.Sprintf("Press %%s whenever you need it. It’s also in your %s.", t.TrayAndDock),
		ReadyChipVoice:   fmt.Sprintf("Voice on %s", t.Computer),
		ReadyChipScreen:  "Screen access",
		ReadyChipTurnOn:  "Turn on",
		ReadyOpenAtLogin: "Open at login",
		ReadyStartBtn:    "Start using Dive Makeup",
	}

	switch code {
	case "de":
		en.Back, en.Continue, en.Skip, en.NotNow = "Zurück", "Weiter", "Überspringen", "Nicht jetzt"
		en.TryAgain, en.Cancel, en.Resume, en.Save, en.Connect = "Erneut versuchen", "Abbrechen", "Fortsetzen", "Speichern", "Verbinden"
		en.WelcomeTitle = "Dein Computer,\nper Sprache"
		en.WelcomeBody = "Sag, was du brauchst, oder tippe es. Dive Makeup sieht den Bildschirm und klickt für dich."
		en.WelcomeCTA = "Dive Makeup einrichten"
		en.MicTitle = "Dive Makeup zuhören lassen"
		en.MicTurnOn = "Mikrofon einschalten"
		en.MicSkip = "Ohne Sprache fortfahren"
		en.VoiceTryTitle = "Sag „Nach unten scrollen“"
		en.VoiceHeardTitle = "Verstanden"
		en.AITitle = "Wähle deine KI"
		en.AIDecideLater = "Später entscheiden"
		en.HeroBadge = "Empfohlen"
		en.HeroTitle = "ChatGPT nutzen"
		en.LocalCardTitle = fmt.Sprintf("Auf %s behalten", t.Computer)
		en.KeyCardTitle = "API-Schlüssel nutzen"
		en.ServerCardTitle = "Eigenen Server verbinden"
		en.KeyTitle = "API-Schlüssel einfügen"
		en.ServerTitle = "Eigenen Server verbinden"
		en.AccessTitle = "Hilfe auf dem Bildschirm"
		en.AccessClickTitle = "Klicken und tippen"
		en.AccessScreenTitle = "Bildschirm sehen"
		en.AccessTurnOn = "Einschalten"
		en.ShortcutTitle = "Überall aufrufen"
		en.ReadyTitle = "Dive Makeup ist bereit"
		en.ReadyOpenAtLogin = "Bei Anmeldung öffnen"
		en.ReadyStartBtn = "Dive Makeup starten"
		en.PracticeTryBtn = "Ausprobieren"
		en.PracticeShotLabel = "Bild"
	case "es":
		en.Back, en.Continue, en.Skip, en.NotNow = "Atrás", "Continuar", "Omitir", "Ahora no"
		en.TryAgain, en.Cancel, en.Resume, en.Save, en.Connect = "Reintentar", "Cancelar", "Reanudar", "Guardar", "Conectar"
		en.WelcomeTitle = "Tu equipo,\npor voz"
		en.WelcomeBody = "Di lo que necesitas o escríbelo. Dive Makeup ve tu pantalla y hace clic por ti."
		en.WelcomeCTA = "Configurar Dive Makeup"
		en.MicTitle = "Deja que Dive Makeup te escuche"
		en.MicTurnOn = "Activar micrófono"
		en.MicSkip = "Continuar sin voz"
		en.VoiceTryTitle = "Di “Bajar”"
		en.VoiceHeardTitle = "Te ha escuchado"
		en.AITitle = "Elige tu IA"
		en.AIDecideLater = "Decidir luego"
		en.HeroBadge = "Ideal para la mayoría"
		en.HeroTitle = "Usar ChatGPT"
		en.LocalCardTitle = fmt.Sprintf("Mantener en %s", t.Computer)
		en.KeyCardTitle = "Usar clave de API"
		en.ServerCardTitle = "Conectar tu servidor"
		en.KeyTitle = "Pega tu clave de API"
		en.ServerTitle = "Conectar tu servidor"
		en.AccessTitle = "Permite ayuda en pantalla"
		en.AccessClickTitle = "Hacer clic y escribir"
		en.AccessScreenTitle = "Ver tu pantalla"
		en.AccessTurnOn = "Activar"
		en.ShortcutTitle = "Ábrelo desde cualquier sitio"
		en.ReadyTitle = "Dive Makeup está listo"
		en.ReadyOpenAtLogin = "Abrir al iniciar sesión"
		en.ReadyStartBtn = "Empezar a usar Dive Makeup"
		en.PracticeTryBtn = "Probar"
		en.PracticeShotLabel = "Captura"
	case "fr":
		en.Back, en.Continue, en.Skip, en.NotNow = "Retour", "Continuer", "Passer", "Plus tard"
		en.TryAgain, en.Cancel, en.Resume, en.Save, en.Connect = "Réessayer", "Annuler", "Reprendre", "Enregistrer", "Connecter"
		en.WelcomeTitle = "Votre ordinateur,\nà la voix"
		en.WelcomeBody = "Dites ce que vous voulez ou tapez-le. Dive Makeup voit votre écran et clique pour vous."
		en.WelcomeCTA = "Configurer Dive Makeup"
		en.MicTitle = "Laisser Dive Makeup vous entendre"
		en.MicTurnOn = "Activer le microphone"
		en.MicSkip = "Continuer sans voix"
		en.VoiceTryTitle = "Dites « Faire défiler »"
		en.VoiceHeardTitle = "C’est entendu"
		en.AITitle = "Choisissez votre IA"
		en.AIDecideLater = "Décider plus tard"
		en.HeroBadge = "Recommandé"
		en.HeroTitle = "Utiliser ChatGPT"
		en.LocalCardTitle = fmt.Sprintf("Garder sur %s", t.Computer)
		en.KeyCardTitle = "Utiliser une clé API"
		en.ServerCardTitle = "Connecter votre serveur"
		en.KeyTitle = "Collez votre clé API"
		en.ServerTitle = "Connecter votre serveur"
		en.AccessTitle = "Autoriser l’aide à l’écran"
		en.AccessClickTitle = "Cliquer et saisir"
		en.AccessScreenTitle = "Voir votre écran"
		en.AccessTurnOn = "Activer"
		en.ShortcutTitle = "L’appeler partout"
		en.ReadyTitle = "Dive Makeup est prêt"
		en.ReadyOpenAtLogin = "Ouvrir à la connexion"
		en.ReadyStartBtn = "Commencer avec Dive Makeup"
		en.PracticeTryBtn = "Essayer"
		en.PracticeShotLabel = "Capture"
	}
	return en
}
