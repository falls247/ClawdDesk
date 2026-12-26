package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

//go:embed assets/*
var assets embed.FS

func lib(s string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(os.Getenv("SystemRoot") + "\\System32\\" + s + ".dll")
}

var u = lib("user32")
var g = lib("gdi32")
var sh = lib("shell32")
var k = lib("kernel32")
var cache = map[string]*syscall.LazyProc{}

//go:uintptrescapes
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	p := cache[n]
	if p == nil {
		p = d.NewProc(n)
		cache[n] = p
	}
	v, _, _ := p.Call(a...)
	return v
}

//go:uintptrescapes
func ui(n string, a ...uintptr) uintptr { return call(u, n, a...) }
func str(s string) *uint16              { p, _ := syscall.UTF16PtrFromString(s); return p }
func alert(s string) {
	ui("MessageBoxW", 0, uintptr(unsafe.Pointer(str(s))), uintptr(unsafe.Pointer(str("Clawd Desk"))), 0x40040)
}

type wc struct {
	Size, Style                   uint32
	Proc                          uintptr
	C, W                          int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
	Small                         uintptr
}
type nid struct {
	Size                uint32
	Wnd                 uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	Rest                [680]byte
}
type mi struct {
	Size         uint32
	Screen, Work rect
	Flags        uint32
}

var c config
var path string
var win, dc, bmp, old, task uintptr
var bits unsafe.Pointer
var tray nid
var w, h int32
var atlas *image.NRGBA
var start = time.Now()
var m motion
var hidden, held, inMenu, installed bool

var desktopKeys desktopShortcut
var desktopState desktopVisibility
var keyboardHook uintptr

var prev = -1
var scroll zoom

func now() int64    { return time.Since(start).Milliseconds() }
func save()         { b, _ := json.Marshal(c); os.WriteFile(path, b, 0600) }
func cursor() point { var p point; ui("GetCursorPos", uintptr(unsafe.Pointer(&p))); return p }
func work(p point) rect {
	var a mi
	a.Size = 40
	mon := ui("MonitorFromPoint", uintptr(uint32(p.X))|uintptr(uint32(p.Y))<<32, 2)
	ui("GetMonitorInfoW", mon, uintptr(unsafe.Pointer(&a)))
	return a.Work
}
func bound() { c.Pos = fit(c.Pos, work(point{c.Pos.X + w/2, c.Pos.Y + h/2}), w, h) }
func home()  { a := work(cursor()); c.Pos = point{a.R - w - 24, a.B - h - 12}; bound() }
func read(f string) image.Image {
	b, _ := assets.ReadFile("assets/" + f + ".png")
	im, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		panic(e)
	}
	return im
}
func resize() {
	if bmp != 0 {
		call(g, "SelectObject", dc, old)
		call(g, "DeleteObject", bmp)
	}
	w = c.Width
	h = w * 13 / 12
	hdr := [11]int32{40, w, -h, 32<<16 | 1}
	bmp = call(g, "CreateDIBSection", dc, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		panic("DIB")
	}
	old = call(g, "SelectObject", dc, bmp)
	prev = -1
}

// setWidth changes the pet width, keeping its bottom center in place.
func setWidth(nw int32) {
	ow, oh := w, h
	c.Width = fixWidth(nw)
	for i, v := range sizes { // nearest preset, for older versions reading the file
		if d, best := v-c.Width, sizes[c.Scale]-c.Width; d*d < best*best {
			c.Scale = i
		}
	}
	resize()
	c.Pos.X += (ow - w) / 2
	c.Pos.Y += oh - h
	bound()
}
func visual(t int64) (int, int, point) {
	f := frame(t)
	if p, active := eyes.offset(t); active && !held && !c.Quiet && (m.row == 0 || auto != 0 && m.row != party && m.row != 5 && m.row != enter) {
		return 10000 + int(p.X+16)*40 + int(p.Y+16), 0, p
	}
	return m.row*8 + f, f, point{}
}
func render() {
	if hidden {
		return
	}
	key, f, offset := visual(now())
	if prev != key {
		sheet, row := atlas, m.row
		if key >= 10000 {
			sheet = look(atlas, offset)
			row = 0
		}
		buf := unsafe.Slice((*uint32)(bits), int(w*h))
		for y := int32(0); y < h; y++ {
			for x := int32(0); x < w; x++ {
				r, g, b, a := sheet.NRGBAAt(f*192+int((x*192+96)/w), row*208+int((y*208+104)/h)).RGBA()
				buf[y*w+x] = a>>8<<24 | r>>8<<16 | g>>8<<8 | b>>8
			}
		}
		prev = key
	}
	size := point{w, h}
	zero := point{}
	blend := uint32(0x01ff0000)
	ui("UpdateLayeredWindow", win, 0, uintptr(unsafe.Pointer(&c.Pos)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&zero)), 0, uintptr(unsafe.Pointer(&blend)), 2)
}
func show(on bool) {
	desktopState.suspended = false
	direct = localDrag{}
	hidden = !on
	listen()
	if hidden {
		ui("KillTimer", win, 1)
		ui("ShowWindow", win, 0)
	} else {
		bound()
		auto = 0
		m.set(0, now())
		render()
		ui("SetWindowPos", win, ^uintptr(0), 0, 0, 0, 0, 0x53)
		ui("SetTimer", win, 1, 50, 0)
	}
}

// keyboardProc ?????????Win+D ????????????????
func keyboardProc(code, message uintptr, data unsafe.Pointer) uintptr {
	if int32(code) >= 0 && (message == 0x100 || message == 0x101 || message == 0x104 || message == 0x105) {
		key := uintptr(*(*uint32)(data))
		down := message == 0x100 || message == 0x104
		isDown := func(v uintptr) bool { return uint16(ui("GetAsyncKeyState", v))&0x8000 != 0 }
		if desktopKeys.update(key, down, isDown(0x5b) || isDown(0x5c), isDown(0x10) || isDown(0x11) || isDown(0x12)) {
			ui("PostMessageW", win, 0x8005, 0, 0)
		}
	}
	return ui("CallNextHookEx", keyboardHook, code, message, uintptr(data))
}

var topCheck topGuard

// keepTopmost は外部（シェル・他アプリ）に外された WS_EX_TOPMOST を戻す。
// 外れたまま HWND_TOPMOST を指定しても無視される状態があったため、
// 効かなければ NOTOPMOST、それでも駄目なら BOTTOM を挟んで指定し直す。
func keepTopmost(t int64) {
	if !topCheck.due(t) || ui("GetWindowLongPtrW", win, ^uintptr(19))&8 != 0 {
		return
	}
	for _, after := range []uintptr{0, ^uintptr(1), 1} { // なし, HWND_NOTOPMOST, HWND_BOTTOM
		if after != 0 {
			ui("SetWindowPos", win, after, 0, 0, 0, 0, 0x13)
		}
		ui("SetWindowPos", win, ^uintptr(0), 0, 0, 0, 0, 0x13) // HWND_TOPMOST, NOSIZE|NOMOVE|NOACTIVATE
		if ui("GetWindowLongPtrW", win, ^uintptr(19))&8 != 0 {
			return
		}
	}
}

func addTray() {
	installed = call(sh, "Shell_NotifyIconW", 0, uintptr(unsafe.Pointer(&tray))) != 0
	if !installed {
		ui("SetTimer", win, 2, 1500, 0)
	} else {
		ui("KillTimer", win, 2)
	}
}

// mouseButtonsHeld は左・右・中ボタンのいずれかが物理的に押されているかを返す。
func mouseButtonsHeld() bool {
	for _, vk := range []uintptr{1, 2, 4} {
		if uint16(ui("GetAsyncKeyState", vk))&0x8000 != 0 { // 戻り値はSHORT。上位ビットは不定
			return true
		}
	}
	return false
}

// waitButtonsReleased は全ボタンが離れるか timeout が過ぎるまで待つ。
func waitButtonsReleased(timeout time.Duration) {
	for end := time.Now().Add(timeout); mouseButtonsHeld() && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
}
func menu() {
	if inMenu {
		return
	}
	resetWatch()
	inMenu = true
	defer func() { inMenu = false }()
	// 左右ボタンをほぼ同時に押すと、右ボタン解放でメニューが開いた時点で左ボタンが残る。
	// その解放がカーソル直下の項目（隠す／終了）を選択してしまうため、全ボタンが離れるまで待つ。
	waitButtonsReleased(time.Second)
	p := cursor()
	main := ui("CreatePopupMenu")
	defer ui("DestroyMenu", main)
	add := func(menu, id uintptr, label string, on bool) {
		var flags uintptr
		if on {
			flags = 8
		}
		ui("AppendMenuW", menu, flags, id, uintptr(unsafe.Pointer(str(label))))
	}
	sub := func(s string) uintptr {
		v := ui("CreatePopupMenu")
		ui("AppendMenuW", main, 16, v, uintptr(unsafe.Pointer(str(s))))
		return v
	}
	title := "隠す"
	if hidden {
		title = "表示する"
	}
	add(main, 1, title, false)
	add(main, 2, "この画面の右下に呼び戻す", false)
	add(main, 3, "3秒後のマウス位置にペットを移動", false)
	add(main, 5, "完全クリック透過（解除はトレイから）", c.Through)
	add(main, 4, "自動リアクションを休止", c.Quiet)
	a := sub("イベント設定")
	for i, v := range []bool{c.NoInput, c.NoCopy, c.NoCPU, c.NoNight, c.NoAgent} {
		add(a, uintptr(60+i), []string{"タイピング（キーボードのみ）", "ファイル操作", "CPU高負荷", "深夜モード", "エージェント通知"}[i], !v)
	}
	if keyboardFailed {
		add(a, 67, "キーボード通知の登録失敗・再試行", false)
	}
	label := "ドラッグに反応（読み取り専用）"
	if failed {
		label += " ※登録失敗"
	}
	add(a, 66, label, !c.NoDrag)
	add(a, 69, "Enterキー（Enterのみ判定）", !c.NoEnter)
	more := ui("CreatePopupMenu")
	ui("AppendMenuW", a, 16, more, uintptr(unsafe.Pointer(str("Enter 2回押しの追加アクション"))))
	every := extraEvery(c.NoExtra, c.ExtraEvery)
	for _, n := range extraChoices(every) {
		add(more, uintptr(100+n), extraLabel(n), n == every)
	}
	add(a, 68, "スクロール方向に視線を動かす", !c.NoScroll)
	add(a, 70, "矢印キーの方向に視線を動かす", !c.NoArrow)
	add(a, 65, "作業中の通知をリセット", false)
	a = sub("衣装")
	for i, s := range names {
		add(a, uintptr(10+i), s, i == c.Skin)
	}
	a = sub("サイズ")
	for i, v := range sizes {
		add(a, uintptr(20+i), fmt.Sprintf("%d px", v), v == c.Width)
	}
	ui("AppendMenuW", a, 0x800, 0, 0)
	ui("AppendMenuW", a, 1, 0, uintptr(unsafe.Pointer(str(fmt.Sprintf("現在 %d px（Ctrl＋ホイールで変更）", c.Width)))))
	a = sub("アクション")
	for i, s := range []string{"待機", "右走り", "左走り", "手を振る", "ジャンプ", "失敗 ＞ ＜", "考え中", "作業中", "レビュー"} {
		add(a, uintptr(30+i), s, false)
	}
	a = sub("追加アクション")
	for i, label := range []string{"タイピング", "居眠り", "熟睡", "飛び起きる", "汗", "荷物運び", "怒る", "目が回る", "夜ふかし", "進捗", "エージェント作業", "完了", "Enterキー"} {
		add(a, uintptr(39+i), label, false)
	}
	ui("AppendMenuW", main, 0x800, 0, 0)
	ui("AppendMenuW", main, 1, 0, uintptr(unsafe.Pointer(str(versionLabel(version)))))
	add(main, 9, "終了", false)
	ui("SetForegroundWindow", win)
	id := ui("TrackPopupMenu", main, 0x182, uintptr(p.X), uintptr(p.Y), 0, win, 0)
	ui("PostMessageW", win, 0, 0, 0)
	switch {
	case id == 0:
		return
	case id == 1:
		show(hidden)
	case id == 2:

		home()
		show(true)
	case id == 3:
		ui("SetTimer", win, 3, 3000, 0)
	case id == 5:
		c.Through = !c.Through
		ui("SetWindowLongPtrW", win, ^uintptr(19), overlayStyle())
		ui("SetWindowPos", win, 0, 0, 0, 0, 0, 0x37)
	case id == 67:
		listenKeys()
	case id == 69:
		c.NoEnter = !c.NoEnter
		sig.keys = strikes{}
		sig.more = encore{}
		listenKeys()
	case id == 70:
		c.NoArrow = !c.NoArrow
		eyes = gaze{}
		listenKeys()
	case id == 68:
		c.NoScroll = !c.NoScroll
		listen()
	case id == 66:
		c.NoDrag = !c.NoDrag
		listen()
	case id == 4:
		c.Quiet = !c.Quiet
		listen()
		auto = 0
		m.set(0, now())
	case id == 9:
		ui("DestroyWindow", win)
		return
	case id >= 10 && id < 10+uintptr(len(names)):
		c.Skin = int(id) - 10
		atlas = read(fmt.Sprint(c.Skin)).(*image.NRGBA)
		prev = -1
		show(true)
	case id >= 20 && id < 26:
		setWidth(sizes[id-20])
		show(true)
	case id >= 100 && id <= 100+extraMax:
		c.NoExtra = id == 100
		if id > 100 {
			c.ExtraEvery = int(id) - 100
		}
		sig.more = encore{}
	case id >= 60 && id <= 65:
		switch id {
		case 60:
			c.NoInput = !c.NoInput
			listenKeys()
		case 61:
			c.NoCopy = !c.NoCopy
		case 62:
			c.NoCPU = !c.NoCPU
		case 63:
			c.NoNight = !c.NoNight
		case 64:
			c.NoAgent = !c.NoAgent
			sig = signals{}
		case 65:
			sig = signals{}
		}
	case id >= 30 && id <= 51:
		show(true)
		m.set(int(id)-30, now())
	}
	save()
	render()
}
func proc(hwnd, msg, wp, lp uintptr) uintptr {
	if task != 0 && msg == task {
		addTray()
		return 0
	}
	switch msg {
	case 0x8005:
		target := desktopState.toggle(!hidden)
		state := desktopState
		if target != !hidden {
			show(target)
		}
		desktopState = state
	case 0x8003:
		if !c.NoAgent && wp >= 1 && wp <= 4 {
			sig.event(wp, lp, now())
		}
	case 0x8002:

		home()
		show(true)
		save()
	case 0xff:
		observe(lp)
		return ui("DefWindowProcW", hwnd, msg, wp, lp)
	case 0x84:
		if c.Through {
			return ^uintptr(0)
		}
		return ui("DefWindowProcW", hwnd, msg, wp, lp)
	case 0x201:
		startPet(1)
	case 0x204:
		startPet(4)
	case 0x202, 0x205:
		if direct.tracker.button != 0 {
			if msg == 0x202 {
				updatePet(2, cursor())
			} else {
				updatePet(8, cursor())
			}
		}
	case 0x20a: // WM_MOUSEWHEEL over the pet. Only Ctrl (MK_CONTROL) + wheel resizes.
		if wp&8 == 0 || hidden || held || inMenu || direct.tracker.button != 0 {
			return ui("DefWindowProcW", hwnd, msg, wp, lp)
		}
		if nw := scroll.wheel(c.Width, int16(wp>>16)); nw != c.Width {
			setWidth(nw)
			render()
			save()
		}
	case 0x8004:
		menu()
	case 0x8001:
		if lp == 0x205 {
			menu()
		} else if lp == 0x202 {
			show(hidden)
		}
	case 0x7e, 0x1a:
		if w > 0 && !held && dc != 0 {
			bound()
			render()
		}
	case 0x113:
		if wp == 3 {
			ui("KillTimer", win, 3)
			p := cursor()
			c.Pos = point{p.X - w/2, p.Y - h/2}
			show(true)
			save()
			return 0
		}
		if wp == 2 {
			addTray()
			return 0
		}
		if !hidden {
			if direct.tracker.button != 0 {
				if now()-direct.tracker.last > 30000 {
					direct = localDrag{}
					listen()
					bound()
					save()
					ui("SetTimer", win, 1, 50, 0)
				} else {
					if p := cursor(); p != direct.tracker.previous {
						updatePet(0, p)
					}
					if direct.tracker.active {
						render()
					}
				}
			}
			if watch.button != 0 && now()-watch.last > 30000 {
				resetWatch()
			}
			t := now()
			keepTopmost(t)
			monitor(t)
			key, _, _ := visual(t)
			if key != prev {
				render()
			}
		}
	case 2:
		if keyboardHook != 0 {
			ui("UnhookWindowsHookEx", keyboardHook)
		}
		save()
		call(sh, "Shell_NotifyIconW", 2, uintptr(unsafe.Pointer(&tray)))

		ui("PostQuitMessage", 0)
	default:
		return ui("DefWindowProcW", hwnd, msg, wp, lp)
	}
	return 0
}
func main() {
	runtime.LockOSThread()

	ui("SetProcessDpiAwarenessContext", ^uintptr(3))
	name := str("ClawdDesk.71D84")
	other := ui("FindWindowW", uintptr(unsafe.Pointer(name)), 0)
	if notify(other) {
		return
	}
	if other != 0 {
		ui("PostMessageW", other, 0x8002, 0, 0)
		return
	}
	dir, _ := os.UserConfigDir()
	dir = filepath.Join(dir, "ClawdDesk")
	os.MkdirAll(dir, 0700)
	path = filepath.Join(dir, "settings.json")
	b, _ := os.ReadFile(path)
	var fresh bool
	c, fresh = decodeConfig(b, len(sizes))
	atlas = read(fmt.Sprint(c.Skin)).(*image.NRGBA)
	icon := read("tray")
	var mask [128]byte
	var pix [1024]uint32
	for j := range pix {
		r, g, b, a := icon.At(j%32, j/32).RGBA()
		pix[j] = a>>8<<24 | r>>8<<16 | g>>8<<8 | b>>8
		if a == 0 {
			mask[j/8] |= 128 >> uint(j%8)
		}
	}
	inst := call(k, "GetModuleHandleW", 0)
	ico := ui("CreateIcon", inst, 32, 32, 1, 32, uintptr(unsafe.Pointer(&mask)), uintptr(unsafe.Pointer(&pix)))
	if ico == 0 {
		ico = ui("LoadIconW", 0, 32512)
	}
	cl := wc{Proc: syscall.NewCallback(proc), Instance: inst, Icon: ico, Cursor: ui("LoadCursorW", 0, 32649), Name: name}
	cl.Size = uint32(unsafe.Sizeof(cl))
	ui("RegisterClassExW", uintptr(unsafe.Pointer(&cl)))
	win = ui("CreateWindowExW", overlayStyle(), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(str("Clawd Desk"))), 0x80000000, 0, 0, 0, 0, 0, 0, inst, 0)
	if win == 0 {
		alert("ウィンドウを作成できなかった")
		return
	}
	dc = call(g, "CreateCompatibleDC", 0)
	resize()
	if fresh {
		home()
	}

	task = ui("RegisterWindowMessageW", uintptr(unsafe.Pointer(str("TaskbarCreated"))))
	tray = nid{Size: 976, Wnd: win, ID: 1, Flags: 7, Callback: 0x8001, Icon: ico}
	tip := "Clawd Desk ｜ 左クリックで表示切替・右クリックで設定"
	copy(tray.Tip[:], syscall.StringToUTF16(tip))
	addTray()
	show(true)
	keyboardHook = ui("SetWindowsHookExW", 13, syscall.NewCallback(keyboardProc), inst, 0)
	if keyboardHook == 0 {
		alert("Win+D ???????????????????????????????")
	}
	var message [6]uintptr
	for int32(ui("GetMessageW", uintptr(unsafe.Pointer(&message)), 0, 0, 0)) > 0 {
		ui("TranslateMessage", uintptr(unsafe.Pointer(&message)))
		ui("DispatchMessageW", uintptr(unsafe.Pointer(&message)))
	}
}
