package app

import s "github.com/egoist/mygo/style"

// Sizes are logical pixels. Keep the list's default compact while giving
// paragraphs a separate measure and leading, independent of the window.
const (
	labelSize      = 13
	panelSize      = 14
	readingSize    = 15
	readingLeading = 1.65
	readingWidth   = 42 * readingSize
	titleSize      = 20
)

var (
	captionText   = s.Of(s.FontSize(11), s.LineHeight(15.0/11))
	detailText    = s.Of(s.FontSize(12), s.LineHeight(17.0/12))
	labelText     = s.Of(s.FontSize(labelSize), s.LineHeight(18.0/labelSize))
	panelText     = s.Of(s.FontSize(panelSize), s.LineHeight(20.0/panelSize))
	dialogHeading = s.Of(s.FontSize(15), s.LineHeight(1.4), s.FontWeight(600), s.Balance(true))
	titleText     = s.Of(s.FontSize(titleSize), s.LineHeight(1.4), s.FontWeight(600))
	speedText     = s.Of(s.FontSize(36), s.FontWeight(700), s.FontFeatures("tnum"))
	// For copy written by the app. Never insert spaces into user text.
	messageText = s.Of(s.LineHeight(1.5), s.Pretty(true))
)
