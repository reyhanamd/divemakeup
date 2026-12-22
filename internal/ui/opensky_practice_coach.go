package ui

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/control"
)

const (
	osPracticeCoachWidth  = 640
	osPracticeCoachHeight = 148
)

// PracticeCoachState holds reactive state for the standalone bottom-docked Night-Blue #coach panel.
type PracticeCoachState struct {
	Lang               *ui.Signal[Language]
	ReduceTransparency *ui.Signal[bool]
	TaskIndex          *ui.Signal[int]     // 0..2
	TasksDone          *ui.Signal[[3]bool] // completion flags for the 3 desktop practice tasks
	OSOverride         string

	OnBack     func()
	OnSkip     func()
	OnContinue func()
	OnTryTask  func(index int)
}

// NewPracticeCoachState constructs a default standalone Practice Coach panel state.
func NewPracticeCoachState(lang Language) *PracticeCoachState {
	return &PracticeCoachState{
		Lang:               ui.NewSignal(lang),
		ReduceTransparency: ui.NewSignal(false),
		TaskIndex:          ui.NewSignal(0),
		TasksDone:          ui.NewSignal([3]bool{}),
	}
}

func (st *PracticeCoachState) effectiveOS() string {
	if st != nil && st.OSOverride != "" {
		return st.OSOverride
	}
	return runtime.GOOS
}

// PracticeCoachWindowOptions configures the frameless bottom-docked Night-Blue #coach panel window.
// Caller MUST apply win.SetContentProtection(true) immediately after creation.
func PracticeCoachWindowOptions(state *PracticeCoachState) mygo.WindowOptions {
	lang := LangEN
	if state != nil && state.Lang != nil {
		lang = state.Lang.Peek()
	}
	oc := openskyCopyFor(lang, runtime.GOOS)
	return mygo.WindowOptions{
		Title:          oc.Practice1Title,
		Width:          osPracticeCoachWidth,
		Height:         osPracticeCoachHeight,
		UseContentSize: true,
		Frameless:      true,
		Transparent:    true,
		Panel:          true,
		DisableFocus:   true,
		Hidden:         true,
		DisableResize:  true,
		Vibrancy:       PlatformVibrancyForOS(runtime.GOOS, true),
		CornerRadius:   PlatformFloatingCornerRadius(runtime.GOOS),
		Content:        ui.View(func() { RenderPracticeCoach(state) }),
	}
}

func practiceTaskCopy(oc openskySetupCopy, idx int) (title, sub string) {
	switch idx {
	case 1:
		return oc.Practice2Title, oc.Practice2Sub
	case 2:
		return oc.Practice3Title, oc.Practice3Sub
	default:
		return oc.Practice1Title, oc.Practice1Sub
	}
}

// renderPracticeCoachCard draws the shared Night-Blue #coach surface with title, subtitle,
// circular < Back button, 3 progress dots (• ◦ ◦), and Skip -> Continue action.
func renderPracticeCoachCard(
	oc openskySetupCopy,
	rad RadiusSpec,
	reduceTransparency bool,
	taskIdx int,
	done [3]bool,
	onBack func(),
	onSkipOrContinue func(),
	onTry func(idx int),
) {
	if taskIdx < 0 {
		taskIdx = 0
	}
	if taskIdx > 2 {
		taskIdx = 2
	}
	title, sub := practiceTaskCopy(oc, taskIdx)
	curDone := done[taskIdx]
	if curDone {
		sub = oc.PracticeDone
	}

	ui.Column().Style(
		openskyCardStyle(reduceTransparency),
		s.Width(s.Fill),
		s.Padding(s.Pad(20, 24, 16, 24)),
		s.Gap(14),
		s.Radius(rad.Window),
	).Label("Practice coach").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(
					s.FontSize(osTypeTitle),
					s.FontWeight(640),
					s.TextColor(osText),
					s.LetterSpacing(-0.5),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
				ui.Text(sub).Style(
					s.FontSize(osTypeBody),
					s.TextColor(osText2),
					s.SingleLine(true),
					s.Ellipsis("…"),
				)
			})
			if onTry != nil && !curDone {
				ui.Row().Style(styleOpenskySecondaryBtn, s.Radius(rad.Pill), s.NoShrink(true)).Label(oc.PracticeTryBtn).OnClick(func() {
					onTry(taskIdx)
				}).Children(func() {
					ui.Icon(iconPlay).Style(s.Width(13), s.Height(13), s.TextColor(osText))
					ui.Text(oc.PracticeTryBtn).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
				})
			}
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14)).Children(func() {
			ui.Row().Style(styleOpenskyBackCircle).Label(oc.Back).OnClick(func() {
				if onBack != nil {
					onBack()
				}
			}).Children(func() {
				ui.Icon(iconOSBack).Style(s.Width(16), s.Height(16), s.TextColor(osText))
			})

			// 3 progress dots (• ◦ ◦)
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).AccessHidden(true).Children(func() {
				for i := 0; i < 3; i++ {
					col := osRGBA(0xff, 0xff, 0xff, 0x44)
					if done[i] {
						col = osOK
					} else if i == taskIdx {
						col = osPrimary
					}
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(col))
				}
			})

			ui.Spacer()

			if curDone {
				ui.Row().Style(styleOpenskyPrimaryBtn, s.Height(36), s.Radius(rad.Pill)).Label(oc.Continue).OnClick(func() {
					if onSkipOrContinue != nil {
						onSkipOrContinue()
					}
				}).Children(func() {
					ui.Text(oc.Continue).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
				})
			} else {
				ui.Row().Style(styleOpenskyQuietLink, s.Height(34)).Label(oc.Skip).OnClick(func() {
					if onSkipOrContinue != nil {
						onSkipOrContinue()
					}
				}).Children(func() {
					ui.Text(oc.Skip).Style(s.FontSize(osTypeBody), s.FontWeight(s.Medium), s.TextColor(osText2), s.NoWrap(true))
				})
			}
		})
	})
}

// RenderPracticeCoach renders the standalone bottom-docked Night-Blue #coach floating panel.
func RenderPracticeCoach(state *PracticeCoachState) {
	if state == nil {
		return
	}
	ctx := ui.Current()
	applyGlacierTheme(ctx, ThemeDark, true)
	rad := RadiusSpecForOS(state.effectiveOS())

	ui.Dynamic(func() {
		lang := LangEN
		if state.Lang != nil {
			lang = state.Lang.Get()
		}
		rt := state.ReduceTransparency != nil && state.ReduceTransparency.Get()
		idx := 0
		if state.TaskIndex != nil {
			idx = state.TaskIndex.Get()
		}
		var done [3]bool
		if state.TasksDone != nil {
			done = state.TasksDone.Get()
		}
		oc := openskyCopyFor(lang, state.effectiveOS())

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.End), s.Background(s.Transparent)).Children(func() {
			renderPracticeCoachCard(
				oc, rad, rt, idx, done,
				func() {
					if state.TaskIndex != nil && state.TaskIndex.Peek() > 0 {
						state.TaskIndex.Set(state.TaskIndex.Peek() - 1)
						return
					}
					if state.OnBack != nil {
						state.OnBack()
					}
				},
				func() {
					cur := 0
					if state.TaskIndex != nil {
						cur = state.TaskIndex.Peek()
					}
					if cur < 2 {
						if state.TaskIndex != nil {
							state.TaskIndex.Set(cur + 1)
						}
						if state.OnSkip != nil && !done[cur] {
							state.OnSkip()
						}
						return
					}
					if state.OnContinue != nil {
						state.OnContinue()
					} else if state.OnSkip != nil {
						state.OnSkip()
					}
				},
				state.OnTryTask,
			)
		})
	})
}

// renderEmbeddedPracticeStep renders the bright-sky desktop mockup + bottom-docked #coach card
// inside the 720×596 Setup Wizard OnboardingStepPractice screen (matching practice-1.jpg).
func renderEmbeddedPracticeStep(state *OnboardingUIState, lang Language, goos string, rad RadiusSpec, rt bool) {
	oc := openskyCopyFor(lang, goos)
	taskIdx := 0
	if state.PracticeActiveIdx != nil {
		taskIdx = state.PracticeActiveIdx.Get()
	}
	if taskIdx < 0 {
		taskIdx = 0
	}
	if taskIdx > 2 {
		taskIdx = 2
	}
	done := [3]bool{
		state.CoachTaskCircleDone != nil && state.CoachTaskCircleDone.Get(),
		state.CoachTaskSkillDone != nil && state.CoachTaskSkillDone.Get(),
		state.CoachTaskSafetyDone != nil && state.CoachTaskSafetyDone.Get(),
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(s.Pad(20, 44, 24, 64)), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
		// Top mini live listening Bar matching practice-1.jpg.
		ui.Row().Style(
			openskyCardStyle(rt),
			s.Width(232), s.Height(40), s.Padding(s.Pad(0, 6)), s.Gap(9),
			s.Align(s.Center), s.Radius(rad.Bar),
		).AccessHidden(true).Children(func() {
			renderOpenskyAppIcon(28, 8)
			ui.Box().Style(s.Grow(1), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
				paintOpenskyVoiceWave(p, r, 0.35, 0.3)
			})
			ui.Box().Style(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Background(osPrimary)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2), s.Background(osOnLight))
			})
		})

		// Stylized clean desktop file previews matching practice-1.jpg (pure shapes, zero raster files).
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Padding(s.Pad(16, 20, 8, 20)), s.Gap(16)).AccessHidden(true).Children(func() {
			type mockShot struct {
				col   s.Color
				label string
			}
			shots := []mockShot{
				{osRGBA(0xf2, 0x8b, 0x5c, 0xff), oc.PracticeShotLabel + " 1"},
				{osRGBA(0x4b, 0x9b, 0xf2, 0xff), oc.PracticeShotLabel + " 2"},
				{osRGBA(0x52, 0xb8, 0x95, 0xff), oc.PracticeShotLabel + " 3"},
				{osRGBA(0x8e, 0x6f, 0xe8, 0xff), oc.PracticeShotLabel + " 4"},
				{osRGBA(0xea, 0xb8, 0x4b, 0xff), oc.PracticeShotLabel + " 5"},
			}
			for _, sh := range shots {
				ui.Column().Style(s.Gap(6), s.Align(s.Center), s.Width(76)).Children(func() {
					ui.Column().Style(
						s.Width(62), s.Height(42), s.Radius(6), s.Padding(s.Pad(8, 10)), s.Gap(5),
						s.Background(sh.col), s.BorderWidth(1.5), s.BorderColor(osRGBA(0xff, 0xff, 0xff, 0x88)),
					).Children(func() {
						ui.Box().Style(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(osRGBA(0xff, 0xff, 0xff, 0x77)))
						ui.Box().Style(s.Width(30), s.Height(3), s.Radius(2), s.Background(osRGBA(0xff, 0xff, 0xff, 0x55)))
					})
					ui.Text(sh.label).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Medium), s.TextColor(osPrimary))
				})
			}
		})

		// Bottom-docked Night-Blue #coach card.
		renderPracticeCoachCard(
			oc, rad, rt, taskIdx, done,
			func() {
				if state.PracticeActiveIdx != nil && state.PracticeActiveIdx.Peek() > 0 {
					state.PracticeActiveIdx.Set(state.PracticeActiveIdx.Peek() - 1)
					return
				}
				if state.OnBack != nil {
					state.OnBack()
				}
			},
			func() {
				cur := 0
				if state.PracticeActiveIdx != nil {
					cur = state.PracticeActiveIdx.Peek()
				}
				if cur < 2 {
					if state.PracticeActiveIdx != nil {
						state.PracticeActiveIdx.Set(cur + 1)
					}
					return
				}
				if state.OnAdvancePractice != nil {
					state.OnAdvancePractice()
				} else {
					state.Step.Set(control.OnboardingStepComplete)
				}
			},
			func(idx int) {
				ids := [3]string{"circle", "skill", "safety"}
				if state.OnRunCoachTask != nil {
					state.OnRunCoachTask(ids[idx])
				} else if state.OnRunSandbox != nil {
					state.OnRunSandbox(ids[idx])
				}
				switch idx {
				case 0:
					if state.CoachTaskCircleDone != nil {
						state.CoachTaskCircleDone.Set(true)
					}
				case 1:
					if state.CoachTaskSkillDone != nil {
						state.CoachTaskSkillDone.Set(true)
					}
				case 2:
					if state.CoachTaskSafetyDone != nil {
						state.CoachTaskSafetyDone.Set(true)
					}
				}
			},
		)
	})
}
