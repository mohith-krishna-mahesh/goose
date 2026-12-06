package main

import (
	"encoding/hex"
	"fmt"
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/mohith-krishna-mahesh/go-textkit/token"
)

const (
	ansiReset = "\x1b[0m"

	colorBackground       = "#0A0B0A"
	colorSurface          = "#111111"
	colorElevated         = "#12120f"
	colorActiveLine       = "#151515"
	colorBorder           = "#393836"
	colorBorderVariant    = "#8992a7"
	colorBorderFocused    = "#8ba4b0"
	colorForeground       = "#BBBBBB"
	colorBrightForeground = "#c5c9c5"
	colorMuted            = "#858585"
	colorAccent           = "#8992a7"
	colorCyan             = "#8ea4a2"
	colorBlue             = "#8ba4b0"
	colorGreen            = "#81B38C"
	colorBrightGreen      = "#A7ECB7"
	colorYellow           = "#c4b28a"
	colorOrange           = "#ff9e3b"
	colorRed              = "#e46876"
	colorError            = "#e82424"
	colorPurple           = "#7574A5"
	colorConstant         = "#87A1C5"
	colorNumber           = "#C05776"
	colorPunctuation      = "#E8E8E8"
	colorSelection        = "#363532"
	colorCreated          = "#8a9a7b"
	colorDeleted          = "#c4746e"
)

// returns the ANSI foreground sequence for a token kind, or the empty string for unhighlighted text
func ansiForKind(kind token.Kind) string {
	switch kind {
	case token.Keyword:
		return ansiForeground(colorGreen)
	case token.Function, token.Method:
		return ansiForeground(colorPurple)
	case token.Type:
		return ansiForeground(colorPurple)
	case token.String:
		return ansiForeground(colorBrightGreen)
	case token.Number:
		return ansiForeground(colorNumber)
	case token.Boolean:
		return ansiForeground(colorOrange)
	case token.Constant:
		return ansiForeground(colorConstant)
	case token.Comment:
		return ansiForeground(colorMuted)
	case token.Operator:
		return ansiForeground(colorForeground)
	case token.Field:
		return ansiForeground(colorForeground)
	case token.Tag:
		return ansiForeground(colorBlue)
	case token.Attribute:
		return ansiForeground(colorYellow)
	case token.Punctuation:
		return ansiForeground(colorPunctuation)
	case token.Variable, token.Builtin:
		return ansiForeground(colorForeground)
	default:
		return ""
	}
}

func ansiForeground(hexColor string) string {
	return ansiColor(hexColor, 38)
}

func ansiBackground(hexColor string) string {
	return ansiColor(hexColor, 48)
}

func ansiSelection() string {
	return ansiForeground(colorForeground) + ansiBackground(colorSelection)
}

func ansiColor(hexColor string, mode int) string {
	rgb, err := hex.DecodeString(hexColor[1:])
	if err != nil || len(rgb) != 3 {
		return ""
	}
	return fmt.Sprintf("\x1b[%d;2;%d;%d;%dm", mode, rgb[0], rgb[1], rgb[2])
}

func hackerLipglossColor(hexColor string) color.Color {
	return lipgloss.Color(hexColor)
}

func applyHackerViewColors(view *tea.View) {
	view.BackgroundColor = hackerLipglossColor(colorBackground)
	view.ForegroundColor = hackerLipglossColor(colorForeground)
}

type hackerHuhTheme struct{}

func (hackerHuhTheme) Theme(isDark bool) *huh.Styles {
	styles := huh.ThemeBase(isDark)
	styles.Form.Base = styles.Form.Base.Background(hackerLipglossColor(colorBackground)).Foreground(hackerLipglossColor(colorForeground))
	styles.Group.Base = styles.Group.Base.Background(hackerLipglossColor(colorBackground)).Foreground(hackerLipglossColor(colorForeground))
	styles.Group.Title = styles.Group.Title.Foreground(hackerLipglossColor(colorAccent))
	styles.Group.Description = styles.Group.Description.Foreground(hackerLipglossColor(colorMuted))
	styles.FieldSeparator = styles.FieldSeparator.Foreground(hackerLipglossColor(colorBorder))
	styles.Help.Ellipsis = styles.Help.Ellipsis.Foreground(hackerLipglossColor(colorMuted))
	styles.Help.ShortKey = styles.Help.ShortKey.Foreground(hackerLipglossColor(colorAccent))
	styles.Help.ShortDesc = styles.Help.ShortDesc.Foreground(hackerLipglossColor(colorMuted))
	styles.Help.ShortSeparator = styles.Help.ShortSeparator.Foreground(hackerLipglossColor(colorBorderVariant))
	styles.Help.FullKey = styles.Help.FullKey.Foreground(hackerLipglossColor(colorAccent))
	styles.Help.FullDesc = styles.Help.FullDesc.Foreground(hackerLipglossColor(colorMuted))
	styles.Help.FullSeparator = styles.Help.FullSeparator.Foreground(hackerLipglossColor(colorBorderVariant))
	styles.Focused = hackerHuhFieldStyles(styles.Focused, colorForeground, colorAccent)
	styles.Blurred = hackerHuhFieldStyles(styles.Blurred, colorMuted, colorBorderVariant)
	return styles
}

func hackerHuhFieldStyles(styles huh.FieldStyles, foreground string, accent string) huh.FieldStyles {
	fg := hackerLipglossColor(foreground)
	ac := hackerLipglossColor(accent)
	styles.Base = styles.Base.Background(hackerLipglossColor(colorBackground)).Foreground(fg)
	styles.Title = styles.Title.Foreground(ac)
	styles.Description = styles.Description.Foreground(hackerLipglossColor(colorMuted))
	styles.ErrorIndicator = styles.ErrorIndicator.Foreground(hackerLipglossColor(colorError))
	styles.ErrorMessage = styles.ErrorMessage.Foreground(hackerLipglossColor(colorError))
	styles.SelectSelector = styles.SelectSelector.Foreground(ac)
	styles.Option = styles.Option.Foreground(fg)
	styles.NextIndicator = styles.NextIndicator.Foreground(ac)
	styles.PrevIndicator = styles.PrevIndicator.Foreground(ac)
	styles.Directory = styles.Directory.Foreground(hackerLipglossColor(colorBlue))
	styles.File = styles.File.Foreground(fg)
	styles.MultiSelectSelector = styles.MultiSelectSelector.Foreground(ac)
	styles.SelectedOption = styles.SelectedOption.Foreground(ac)
	styles.SelectedPrefix = styles.SelectedPrefix.Foreground(ac)
	styles.UnselectedOption = styles.UnselectedOption.Foreground(fg)
	styles.UnselectedPrefix = styles.UnselectedPrefix.Foreground(hackerLipglossColor(colorMuted))
	styles.TextInput.Cursor = styles.TextInput.Cursor.Foreground(ac)
	styles.TextInput.CursorText = styles.TextInput.CursorText.Foreground(fg)
	styles.TextInput.Placeholder = styles.TextInput.Placeholder.Foreground(hackerLipglossColor(colorMuted))
	styles.TextInput.Prompt = styles.TextInput.Prompt.Foreground(ac)
	styles.TextInput.Text = styles.TextInput.Text.Foreground(fg)
	styles.FocusedButton = styles.FocusedButton.Foreground(hackerLipglossColor(colorBackground)).Background(ac)
	styles.BlurredButton = styles.BlurredButton.Foreground(fg).Background(hackerLipglossColor(colorSurface))
	styles.Card = styles.Card.Foreground(fg).Background(hackerLipglossColor(colorSurface)).BorderForeground(hackerLipglossColor(colorBorder))
	styles.NoteTitle = styles.NoteTitle.Foreground(ac)
	styles.Next = styles.Next.Foreground(ac)
	return styles
}

func hackerMarkdownStyles() ansi.StyleConfig {
	return ansi.StyleConfig{
		Document:              ansi.StyleBlock{StylePrimitive: markdownStyle(colorForeground, false)},
		Paragraph:             ansi.StyleBlock{StylePrimitive: markdownStyle(colorForeground, false)},
		Heading:               ansi.StyleBlock{StylePrimitive: markdownStyle(colorAccent, true)},
		H1:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorGreen, true)},
		H2:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorBlue, true)},
		H3:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorPurple, true)},
		H4:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorYellow, true)},
		H5:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorCyan, true)},
		H6:                    ansi.StyleBlock{StylePrimitive: markdownStyle(colorMuted, true)},
		BlockQuote:            ansi.StyleBlock{StylePrimitive: markdownStyle(colorMuted, false)},
		DefinitionList:        ansi.StyleBlock{StylePrimitive: markdownStyle(colorForeground, false)},
		DefinitionTerm:        markdownStyle(colorAccent, true),
		DefinitionDescription: markdownStyle(colorMuted, false),
		HTMLBlock:             ansi.StyleBlock{StylePrimitive: markdownStyle(colorMuted, false)},
		HTMLSpan:              ansi.StyleBlock{StylePrimitive: markdownStyle(colorCyan, false)},
		Text:                  markdownStyle(colorForeground, false),
		Strikethrough:         markdownStrikethroughStyle(colorMuted),
		Emph:                  markdownStyle(colorError, false),
		Strong:                markdownStyle(colorAccent, true),
		HorizontalRule:        markdownStyle(colorBorderVariant, false),
		Item:                  markdownStyle(colorCyan, false),
		Enumeration:           markdownStyle(colorBlue, false),
		Link:                  markdownStyle(colorBlue, false),
		LinkText:              markdownStyle(colorBlue, false),
		Image:                 markdownStyle(colorPurple, false),
		ImageText:             markdownStyle(colorMuted, false),
		Code: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
			Color:           markdownColor(colorBrightGreen),
			BackgroundColor: markdownColor(colorSurface),
		}},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{
				Color:           markdownColor(colorForeground),
				BackgroundColor: markdownColor(colorBackground),
			}},
			Chroma: &ansi.Chroma{
				Text:                markdownStyle(colorForeground, false),
				Error:               markdownStyle(colorError, false),
				Comment:             markdownStyle(colorMuted, false),
				CommentPreproc:      markdownStyle(colorPurple, false),
				Keyword:             markdownStyle(colorGreen, false),
				KeywordReserved:     markdownStyle(colorGreen, false),
				KeywordNamespace:    markdownStyle(colorGreen, false),
				KeywordType:         markdownStyle(colorPurple, false),
				Operator:            markdownStyle(colorForeground, false),
				Punctuation:         markdownStyle(colorPunctuation, false),
				Name:                markdownStyle(colorForeground, false),
				NameBuiltin:         markdownStyle(colorConstant, false),
				NameTag:             markdownStyle(colorBlue, false),
				NameAttribute:       markdownStyle(colorYellow, false),
				NameClass:           markdownStyle(colorPurple, false),
				NameConstant:        markdownStyle(colorConstant, false),
				NameDecorator:       markdownStyle(colorYellow, false),
				NameException:       markdownStyle(colorError, false),
				NameFunction:        markdownStyle(colorPurple, false),
				NameOther:           markdownStyle(colorForeground, false),
				Literal:             markdownStyle(colorBrightGreen, false),
				LiteralNumber:       markdownStyle(colorNumber, false),
				LiteralDate:         markdownStyle(colorOrange, false),
				LiteralString:       markdownStyle(colorBrightGreen, false),
				LiteralStringEscape: markdownStyle(colorRed, false),
				GenericDeleted:      markdownStyle(colorDeleted, false),
				GenericEmph:         markdownStyle(colorRed, false),
				GenericInserted:     markdownStyle(colorCreated, false),
				GenericStrong:       markdownStyle(colorAccent, true),
				GenericSubheading:   markdownStyle(colorBlue, true),
				Background:          ansi.StylePrimitive{BackgroundColor: markdownColor(colorBackground)},
			},
		},
		Table: ansi.StyleTable{StyleBlock: ansi.StyleBlock{StylePrimitive: markdownStyle(colorForeground, false)}},
	}
}

func markdownStyle(color string, bold bool) ansi.StylePrimitive {
	style := ansi.StylePrimitive{Color: markdownColor(color)}
	if bold {
		value := true
		style.Bold = &value
	}
	return style
}

func markdownStrikethroughStyle(color string) ansi.StylePrimitive {
	style := markdownStyle(color, false)
	crossedOut := true
	style.CrossedOut = &crossedOut
	return style
}

func markdownColor(color string) *string {
	return &color
}
