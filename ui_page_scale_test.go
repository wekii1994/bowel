package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/oboo/moho/internal/settings"
)

func TestNormalizedPageScale(t *testing.T) {
	for _, tc := range []struct {
		in, want int
	}{
		{0, 100},
		{-10, 100},
		{20, 60},
		{60, 60},
		{85, 85},
		{100, 100},
		{120, 120},
		{180, 120},
	} {
		if got := settings.NormalizedPageScale(tc.in); got != tc.want {
			t.Errorf("NormalizedPageScale(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestFlutterPrefsPageScaleMigration(t *testing.T) {
	var s settings.Settings
	flutterPrefs{values: map[string]string{"pageScale": "0.75"}}.applyLook(&s)
	if s.PageScale != 75 {
		t.Fatalf("PageScale = %d, want 75", s.PageScale)
	}
	flutterPrefs{values: map[string]string{"pageScale": "1.5"}}.applyLook(&s)
	if s.PageScale != 120 {
		t.Fatalf("clamped PageScale = %d, want 120", s.PageScale)
	}
}

func TestMobilePageScalePreservesPhoneShellAt60Percent(t *testing.T) {
	was := onMobile
	onMobile = true
	defer func() { onMobile = was }()

	u := fixtureUI()
	u.editSnap(func(s *Snapshot) { s.Settings.PageScale = 60 })
	var c *ui.Context
	tt := ui.NewTester(func() { c = ui.Current(); u.view() }, 390, 844)
	defer tt.Close()
	tt.SetInsets(32, 0, 16, 0)
	phoneSettle(tt)

	if z := c.Zoom(); math.Abs(float64(z-0.6)) > 0.001 {
		t.Fatalf("Zoom() = %v, want 0.6", z)
	}
	if u.shell != "phone" {
		t.Fatalf("shell at 390x844 with 60%% scale = %q, want phone", u.shell)
	}
	if got := c.Size().Get().Width; math.Abs(float64(got-650)) > 0.1 {
		t.Fatalf("content width = %v, want 650", got)
	}
}

func TestMobilePageScaleFitsCompactPhoneAt120Percent(t *testing.T) {
	was := onMobile
	onMobile = true
	defer func() { onMobile = was }()

	u := fixtureUI()
	u.editSnap(func(s *Snapshot) { s.Settings.PageScale = 120 })
	var c *ui.Context
	tt := ui.NewTester(func() { c = ui.Current(); u.view() }, 360, 640)
	defer tt.Close()
	tt.SetInsets(24, 0, 16, 0)
	phoneSettle(tt)

	if z := c.Zoom(); math.Abs(float64(z-1.2)) > 0.001 {
		t.Fatalf("Zoom() = %v, want 1.2", z)
	}
	if u.shell != "phone" {
		t.Fatalf("shell at 360x640 with 120%% scale = %q, want phone", u.shell)
	}
	noUntracked(t, tt)
}

func TestMobilePageScaleSettingsControl(t *testing.T) {
	was := onMobile
	onMobile = true
	defer func() { onMobile = was }()

	u := fixtureUI()
	tt := ui.NewTester(u.view, 390, 844)
	defer tt.Close()
	phoneSettle(tt)

	u.page.Set("settings")
	phoneSettle(tt)
	if err := tt.Click("外观"); err != nil {
		t.Fatal(err)
	}
	phoneSettle(tt)

	if !tt.HasText("页面缩放") {
		t.Fatalf("appearance page missing 页面缩放: %q", tt.Texts())
	}
	if tt.HasText("重置") {
		t.Fatal("reset button should be hidden at default 100%")
	}

	// Changing scale via settings shows Reset and updates Zoom, then Reset restores 100%.
	u.setOpt(func(s *settings.Settings) { s.PageScale = 80 })
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("重置") {
		t.Fatal("reset button did not appear at 80%")
	}
	if err := tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if got := settings.NormalizedPageScale(u.shownSettings().PageScale); got != 100 {
		t.Fatalf("after reset PageScale = %d, want 100", got)
	}
}

func TestMobilePageScalePhoneNodeRows(t *testing.T) {
	was := onMobile
	onMobile = true
	defer func() { onMobile = was }()

	for _, scalePct := range []int{60, 120} {
		for _, page := range []string{"provider", "auto"} {
			t.Run(fmt.Sprintf("%s-%d", page, scalePct), func(t *testing.T) {
				u := phoneRowsUI(t, false)
				u.editSnap(func(s *Snapshot) { s.Settings.PageScale = scalePct })
				if page == "provider" {
					u.page.Set("providers")
				}
				const windowW = float32(360)
				const windowH = float32(2400)
				var c *ui.Context
				tt := ui.NewTester(func() {
					c = ui.Current()
					u.view()
				}, windowW, windowH)
				defer tt.Close()
				tt.SetInsets(24, 0, 16, 0)
				phoneSettle(tt)

				switch page {
				case "provider":
					if err := tt.Click("服务商 A"); err != nil {
						t.Fatal(err)
					}
				case "auto":
					u.phoneOpenCell("routes", "media")
				}
				u.cellTab().Set("")
				phoneSettle(tt)

				wantZoom := float32(scalePct) / 100
				if z := c.Zoom(); math.Abs(float64(z-wantZoom)) > 0.001 {
					t.Fatalf("Zoom() = %v, want %v", z, wantZoom)
				}
				if u.shell != "phone" {
					t.Fatalf("shell = %q, want phone", u.shell)
				}

				right := float32(0)
				for _, n := range u.snap.Peek().Nodes {
					nr, ok := tt.Find(n.Display)
					if !ok {
						t.Fatalf("missing node %q: %q", n.Display, tt.Texts())
					}
					via, ping := phoneNumbers(n)
					for _, num := range []string{via, ping} {
						if num == "" {
							continue
						}
						b, ok := tt.Find(num)
						if !ok {
							t.Fatalf("%q missing %s", n.Display, num)
						}
						if right == 0 {
							right = b.X + b.W
						}
						if abs32(b.X+b.W-right) > 0.5 {
							t.Errorf("%q %s right edge = %v, want %v", n.Display, num, b.X+b.W, right)
						}
						if b.X < 0 || b.X+b.W > windowW {
							t.Errorf("%q %s off screen (%v > %v)", n.Display, num, b, windowW)
						}
						if !b.Intersect(nr).Empty() {
							t.Errorf("%q %s overlaps name %v vs %v", n.Display, num, b, nr)
						}
					}
				}
				noUntracked(t, tt)
			})
		}
	}
}

func TestMobilePageScaleSwipeBack(t *testing.T) {
	was := onMobile
	onMobile = true
	defer func() { onMobile = was }()

	for _, scalePct := range []int{60, 120} {
		t.Run(fmt.Sprintf("%d", scalePct), func(t *testing.T) {
			u := fixtureUI()
			u.editSnap(func(s *Snapshot) { s.Settings.PageScale = scalePct })
			u.page.Set("settings")
			tt := ui.NewTester(u.view, 360, 640)
			defer tt.Close()
			tt.SetInsets(24, 0, 16, 0)
			phoneSettle(tt)

			u.phonePush("/settings/sec/general")
			phoneSettle(tt)
			if got := u.phone.router.Path(); got != "/settings/sec/general" {
				t.Fatalf("pushed path = %q, want /settings/sec/general", got)
			}

			g := u.phone.router.BeginBack()
			if g == nil {
				t.Fatal("BeginBack returned nil")
			}
			g.Update(0.4)
			tt.Frame()
			g.Cancel()
			phoneSettle(tt)
			if got := u.phone.router.Path(); got != "/settings/sec/general" {
				t.Fatalf("after Cancel path = %q, want /settings/sec/general", got)
			}

			g = u.phone.router.BeginBack()
			g.Update(0.7)
			tt.Frame()
			g.Finish()
			phoneSettle(tt)
			if got := u.phone.router.Path(); got == "/settings/sec/general" {
				t.Fatalf("after Finish path still %q", got)
			}
			noUntracked(t, tt)
		})
	}
}

func TestMobilePageScaleTabletAndTV(t *testing.T) {
	t.Run("tablet-preserves-shell", func(t *testing.T) {
		wasMobile, wasTablet := onMobile, tabletTest
		onMobile, tabletTest = true, true
		defer func() { onMobile, tabletTest = wasMobile, wasTablet }()

		for _, tc := range []struct {
			w, h      float32
			scalePct  int
			wantUnder bool
		}{
			{800, 600, 120, false},
			{640, 960, 120, true},
			{640, 960, 60, true},
		} {
			u := fixtureUI()
			u.editSnap(func(s *Snapshot) { s.Settings.PageScale = tc.scalePct })
			var c *ui.Context
			var pad, under bool
			tt := ui.NewTester(func() {
				c = ui.Current()
				u.view()
				ui.Dynamic(func() {
					pad = onPad()
					under = railUnderNow()
				})
			}, tc.w, tc.h)
			tt.SetInsets(24, 0, 16, 0)
			tt.Advance(time.Second)

			wantZoom := float32(tc.scalePct) / 100
			if z := c.Zoom(); math.Abs(float64(z-wantZoom)) > 0.001 {
				t.Fatalf("%gx%g@%d%%: Zoom() = %v, want %v", tc.w, tc.h, tc.scalePct, z, wantZoom)
			}
			if u.shell != "tablet" {
				t.Fatalf("%gx%g@%d%%: shell = %q, want tablet", tc.w, tc.h, tc.scalePct, u.shell)
			}
			if !pad {
				t.Fatalf("%gx%g@%d%%: onPad unexpectedly false", tc.w, tc.h, tc.scalePct)
			}
			if under != tc.wantUnder {
				t.Fatalf("%gx%g@%d%%: railUnderNow = %v, want %v", tc.w, tc.h, tc.scalePct, under, tc.wantUnder)
			}
			if tc.w == 800 && tc.scalePct == 120 {
				u.page.Set("settings")
				tt.Advance(time.Second)
				if err := tt.Click("外观"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				if !tt.HasText("页面缩放") {
					t.Fatalf("tablet appearance missing 页面缩放: %q", tt.Texts())
				}
			}
			noUntracked(t, tt)
			tt.Close()
		}
	})

	t.Run("tv-hides-page-scale", func(t *testing.T) {
		wasMobile, wasTV, secs := onMobile, onTV, settingsSections
		onMobile, onTV = true, true
		defer func() { onMobile, onTV, settingsSections = wasMobile, wasTV, secs }()

		u := fixtureUI()
		u.editSnap(func(s *Snapshot) { s.Settings.PageScale = 80 })
		u.page.Set("settings")
		var c *ui.Context
		tt := ui.NewTester(func() { c = ui.Current(); u.view() }, 960, 540)
		defer tt.Close()
		tt.Advance(time.Second)

		if z := c.Zoom(); z != 1 {
			t.Fatalf("TV Zoom() = %v, want 1", z)
		}
		if err := tt.Click("外观"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if tt.HasText("页面缩放") {
			t.Fatalf("TV settings should hide 页面缩放: %q", tt.Texts())
		}
		noUntracked(t, tt)
	})
}
