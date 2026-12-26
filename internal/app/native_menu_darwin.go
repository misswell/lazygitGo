package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// NewWindow fires OnWindowCreated before the shell receives its window.
// Update posts to the next main-thread turn, after the standard and Help
// menus have been installed. Only the main window owns the application menu.
func init() {
	mygo.App.OnWindowCreated(func(win *mygo.Window) {
		win.Update(safeEvent0(func() {
			s := appShell
			if s == nil || s.window != win || win.IsDestroyed() {
				return
			}
			base := mygo.App.Menu()
			if base == nil {
				return
			}
			var commands []nativeMenuCommand
			var language string
			last := -1
			ui.AfterFrame(safeEvent0(func() {
				if s.rev == nil || last == s.rev.Peek() && language == currentLanguage {
					return
				}
				last = s.rev.Peek()
				if commands == nil || language != currentLanguage {
					language = currentLanguage
					menu, next := s.nativeCommandMenu(base)
					mygo.App.SetMenu(menu)
					commands = next
					return
				}
				s.refreshNativeCommands(commands)
			}))
		}))
	})
}
