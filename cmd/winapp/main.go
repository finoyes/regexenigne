package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"regexengine"
)

type appState struct {
	th          *material.Theme
	pattern     widget.Editor
	input       widget.Editor
	replacement widget.Editor
	result      string

	matchBtn   widget.Clickable
	partialBtn widget.Clickable
	findBtn    widget.Clickable
	findAllBtn widget.Clickable
	replaceBtn widget.Clickable
	splitBtn   widget.Clickable

	currentAction string
	showReplace   bool
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Regex Engine"))
		w.Option(app.Size(unit.Dp(700), unit.Dp(650)))

		state := &appState{
			th:            material.NewTheme(),
			currentAction: "match",
			result:        "Click an action button to test regex",
		}

		state.pattern.SetText("[0-9]+")
		state.input.SetText("Order 123 has 45 items at $99")
		state.replacement.SetText("X")

		if err := run(w, state); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window, state *appState) error {
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Check button clicks
			if state.matchBtn.Clicked(gtx) {
				state.currentAction = "match"
				state.showReplace = false
				runRegex(state)
			}
			if state.partialBtn.Clicked(gtx) {
				state.currentAction = "matchPartial"
				state.showReplace = false
				runRegex(state)
			}
			if state.findBtn.Clicked(gtx) {
				state.currentAction = "find"
				state.showReplace = false
				runRegex(state)
			}
			if state.findAllBtn.Clicked(gtx) {
				state.currentAction = "findAll"
				state.showReplace = false
				runRegex(state)
			}
			if state.replaceBtn.Clicked(gtx) {
				state.currentAction = "replace"
				state.showReplace = true
				runRegex(state)
			}
			if state.splitBtn.Clicked(gtx) {
				state.currentAction = "split"
				state.showReplace = false
				runRegex(state)
			}

			drawUI(gtx, state)
			e.Frame(gtx.Ops)
		}
	}
}

func runRegex(state *appState) {
	pattern := state.pattern.Text()
	input := state.input.Text()
	replacement := state.replacement.Text()

	re, err := regexengine.Compile(pattern)
	if err != nil {
		state.result = "Error: " + err.Error()
		return
	}

	switch state.currentAction {
	case "match":
		if re.Match(input) {
			state.result = "FULL MATCH: TRUE\n\nThe entire input matches the pattern."
		} else {
			state.result = "FULL MATCH: FALSE\n\nThe entire input does not match the pattern."
		}

	case "matchPartial":
		if re.MatchPartial(input) {
			state.result = "PARTIAL MATCH: TRUE\n\nThe pattern was found somewhere in the input."
		} else {
			state.result = "PARTIAL MATCH: FALSE\n\nThe pattern was not found anywhere in the input."
		}

	case "find":
		match, found := re.Find(input)
		if found {
			start, end, _ := re.FindIndex(input)
			state.result = fmt.Sprintf("FOUND: \"%s\"\n\nPosition: %d to %d", match, start, end)
		} else {
			state.result = "No match found"
		}

	case "findAll":
		matches := re.FindAll(input)
		if len(matches) > 0 {
			state.result = fmt.Sprintf("Found %d match(es):\n\n", len(matches))
			for i, m := range matches {
				state.result += fmt.Sprintf("  [%d] \"%s\"\n", i+1, m)
			}
		} else {
			state.result = "No matches found"
		}

	case "replace":
		replaced := re.Replace(input, replacement)
		state.result = fmt.Sprintf("REPLACE RESULT:\n\nOriginal:\n%s\n\nReplaced:\n%s", input, replaced)

	case "split":
		parts := re.Split(input)
		if len(parts) > 0 {
			state.result = fmt.Sprintf("Split into %d part(s):\n\n", len(parts))
			for i, p := range parts {
				state.result += fmt.Sprintf("  [%d] \"%s\"\n", i, p)
			}
		} else {
			state.result = "No splits made"
		}
	}
}

func drawUI(gtx layout.Context, state *appState) layout.Dimensions {
	inset := layout.UniformInset(unit.Dp(16))

	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Title
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				title := material.H4(state.th, "Regex Engine")
				title.Color = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
				return title.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),

			// Pattern label
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Body1(state.th, "Pattern:").Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),

			// Pattern input
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				editor := material.Editor(state.th, &state.pattern, "Enter regex pattern...")
				editor.Editor.SingleLine = true
				return drawBorder(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, editor.Layout)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			// Input label
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Body1(state.th, "Test String:").Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),

			// Input text
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				editor := material.Editor(state.th, &state.input, "Enter text to test...")
				gtx.Constraints.Max.Y = gtx.Dp(unit.Dp(80))
				return drawBorder(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, editor.Layout)
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			// Replacement (conditional)
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if !state.showReplace {
					return layout.Dimensions{}
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return material.Body1(state.th, "Replacement:").Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						editor := material.Editor(state.th, &state.replacement, "Replacement text...")
						editor.Editor.SingleLine = true
						return drawBorder(gtx, func(gtx layout.Context) layout.Dimensions {
							return layout.UniformInset(unit.Dp(8)).Layout(gtx, editor.Layout)
						})
					}),
					layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
				)
			}),

			// Action label
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Body1(state.th, "Actions:").Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),

			// Action buttons
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceStart}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.matchBtn, "Match")
						if state.currentAction == "match" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.partialBtn, "Partial")
						if state.currentAction == "matchPartial" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.findBtn, "Find")
						if state.currentAction == "find" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.findAllBtn, "Find All")
						if state.currentAction == "findAll" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.replaceBtn, "Replace")
						if state.currentAction == "replace" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
					layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						btn := material.Button(state.th, &state.splitBtn, "Split")
						if state.currentAction == "split" {
							btn.Background = color.NRGBA{R: 100, G: 150, B: 255, A: 255}
						}
						return btn.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),

			// Result label
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return material.Body1(state.th, "Result:").Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),

			// Result text
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return drawBorder(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(8)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return material.Body2(state.th, state.result).Layout(gtx)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),

			// Help text
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				help := `Syntax: .=any  *=0+  +=1+  ?=0/1  |=or  ()=group  [abc]=class  [^x]=neg  ^=start  $=end`
				label := material.Caption(state.th, help)
				label.Color = color.NRGBA{R: 150, G: 150, B: 150, A: 255}
				return label.Layout(gtx)
			}),
		)
	})
}

func drawBorder(gtx layout.Context, w layout.Widget) layout.Dimensions {
	borderColor := color.NRGBA{R: 100, G: 100, B: 100, A: 255}

	return widget.Border{
		Color: borderColor,
		Width: unit.Dp(1),
	}.Layout(gtx, w)
}

func getSafeSubstring(s string, start, end int) string {
	runes := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	result := string(runes[start:end])
	result = strings.ReplaceAll(result, "\n", " ")
	return result
}

// Ensure image package is imported for color
var _ = image.Point{}
