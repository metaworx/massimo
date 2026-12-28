// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The texts of account mail (AP Mail v1.0, Block 4). A kind of mail
// (mailKinds) has its texts as the keys mail.<kind>.* of the UI's i18n
// files, in all six languages, values as {name} placeholders, and its
// layout in mail/<kind>.tmpl, a text/template that names the texts with
// {{t "<kind>.<key>"}}. The subject is the text mail.<kind>.subject and
// takes no placeholder, so that nothing a user wrote enters it.
//
// A mail is written in its recipient's language (mailLanguage): the "lang"
// of its "ui" preference; else the one its last sign-in asked for
// (users.lang_seen); else English. A request of somebody else chooses it
// never. FR, IT, NL and PL are machine translations, as each file's
// i18n.machineNote says.
//
// A text missing in a language is the English one, with a warning line, so
// that the mail still goes; no subject or body is ever empty. Every value
// is made one line, and one over mailValueRunes is an error, never cut: a
// link would lose the end of its token. A name a user set (mailKind.names)
// is cut to plain words (mailName); its text puts it at the end of a line,
// after fixed words, alone on its template line.

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"text/template"
	"unicode"
	"unicode/utf8"

	"go.metaworx.ch/massimo/internal/mail"
	"go.metaworx.ch/massimo/internal/store"
)

// placeholderRE finds the {name} placeholders of a text.
var placeholderRE = regexp.MustCompile(`\{(\w+)\}`)

//go:embed mail/*.tmpl
var mailTemplates embed.FS

const (
	// mailNameRunes is the longest name a user set that a mail shows.
	mailNameRunes = 40
	// mailValueRunes is the longest value of the server's, a link with its
	// host and token within it.
	mailValueRunes = 1000
	// mailDefaultLanguage writes a mail where the recipient's is unknown.
	mailDefaultLanguage = "en"
)

// mailTexts are the keys mail.* of the UI's i18n files, by language; the
// files are embedded (ui.go).
var mailTexts = sync.OnceValues(func() (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	for _, lang := range store.LabelLanguages {
		raw, err := uiFiles.ReadFile("ui/i18n/" + lang + ".json")
		if err != nil {
			return nil, fmt.Errorf("mail texts: %w", err)
		}
		var all map[string]string
		if err := json.Unmarshal(raw, &all); err != nil {
			return nil, fmt.Errorf("mail texts: %s: %w", lang, err)
		}
		texts := map[string]string{}
		for k, v := range all {
			if strings.HasPrefix(k, "mail.") {
				texts[k] = v
			}
		}
		out[lang] = texts
	}
	return out, nil
})

// mailLanguage is the language of a mail to a user, 0 for a recipient who
// is none.
func (s *Server) mailLanguage(ctx context.Context, userID int64) string {
	st := s.opts.Store
	if st == nil || userID == 0 {
		return mailDefaultLanguage
	}
	if lang := uiLanguage(ctx, st, userID, s.log); lang != "" {
		return lang
	}
	seen, err := st.SeenLanguage(ctx, userID)
	if err != nil {
		s.log.Warn("mail: the recipient's language not read", "error", err)
	}
	if slices.Contains(store.LabelLanguages, seen) {
		return seen
	}
	return mailDefaultLanguage
}

// mailText is the subject and body of a mail of kind to a user, 0 for a
// recipient who is none, in its language. values holds exactly the
// placeholders of the kind, its values and its names.
func (s *Server) mailText(ctx context.Context, userID int64, kind string, values map[string]string) (subject, body string, err error) {
	return renderMail(s.log, kind, s.mailLanguage(ctx, userID), values)
}

// renderMail is mailText in a language; one that is none of the six is
// English.
func renderMail(log *slog.Logger, kind, lang string, values map[string]string) (subject, body string, err error) {
	k, ok := mailKinds[kind]
	if !ok {
		return "", "", fmt.Errorf("mail: unknown kind %q", kind)
	}
	layout, err := mailTemplates.ReadFile("mail/" + kind + ".tmpl")
	if err != nil {
		return "", "", fmt.Errorf("mail: template of %s: %w", kind, err)
	}
	texts, err := mailTexts()
	if err != nil {
		return "", "", err
	}
	return fillMail(log, kind, k, string(layout), texts, lang, values)
}

// fillMail is renderMail with the kind, its template and the texts given.
func fillMail(log *slog.Logger, kind string, k mailKind, layout string, texts map[string]map[string]string, lang string, values map[string]string) (string, string, error) {
	if !slices.Contains(store.LabelLanguages, lang) {
		lang = mailDefaultLanguage
	}
	if len(values) != len(k.serverValues)+len(k.names) {
		return "", "", fmt.Errorf("mail %s: %d values, want %v and %v", kind, len(values), k.serverValues, k.names)
	}
	// find is the text mail.<key> in lang, else in English
	find := func(key string) (string, error) {
		if t := texts[lang]["mail."+key]; t != "" {
			return t, nil
		}
		t := texts[mailDefaultLanguage]["mail."+key]
		if t == "" {
			return "", fmt.Errorf("no text mail.%s", key)
		}
		log.Warn("mail: a text is missing, English sent", "text", "mail."+key, "language", lang)
		return t, nil
	}
	clean := map[string]string{}
	for _, name := range k.serverValues {
		v, ok := values[name]
		if !ok {
			return "", "", fmt.Errorf("mail %s: no value %s", kind, name)
		}
		if n := utf8.RuneCountInString(v); n > mailValueRunes {
			return "", "", fmt.Errorf("mail %s: value %s of %d characters, at most %d", kind, name, n, mailValueRunes)
		}
		clean[name] = mail.OneLine(v, mailValueRunes)
		if slices.Contains(k.logins, name) {
			clean[name] = unlinked(clean[name])
		}
	}
	for _, name := range k.names {
		v, ok := values[name]
		if !ok {
			return "", "", fmt.Errorf("mail %s: no value %s", kind, name)
		}
		if clean[name] = mailName(v); clean[name] == "" {
			unnamed, err := find("common.unnamed")
			if err != nil {
				return "", "", fmt.Errorf("mail %s: %w", kind, err)
			}
			clean[name] = unnamed
		}
	}
	text := func(key string) (string, error) {
		t, err := find(key)
		if err != nil {
			return "", err
		}
		var missing string
		// one pass: a value that looks like a placeholder stays as it is
		t = placeholderRE.ReplaceAllStringFunc(t, func(p string) string {
			v, ok := clean[p[1:len(p)-1]]
			if !ok {
				missing = p
			}
			return v
		})
		if missing != "" {
			return "", fmt.Errorf("mail.%s: no value for %s", key, missing)
		}
		return t, nil
	}
	subject, err := find(kind + ".subject")
	if err != nil || placeholderRE.MatchString(subject) {
		return "", "", fmt.Errorf("mail.%s.subject in %s: missing, or takes a value", kind, lang)
	}
	tmpl, err := template.New(kind).Funcs(template.FuncMap{"t": text, "has": func(name string) bool { return clean[name] != "" }}).Parse(layout)
	if err != nil {
		return "", "", fmt.Errorf("mail %s: %w", kind, err)
	}
	var body strings.Builder
	if err := tmpl.Execute(&body, nil); err != nil {
		return "", "", fmt.Errorf("mail %s: %w", kind, err)
	}
	if strings.TrimSpace(body.String()) == "" {
		return "", "", fmt.Errorf("mail %s: an empty body", kind)
	}
	return subject, body.String(), nil
}

// unlinked is a login name as a mail shows it, which no mail program reads
// as a link or an address: a space stands on each side of every dot and @ (a
// login name holds no other sign a link is made of). A name without them is
// whole.
func unlinked(login string) string {
	return strings.NewReplacer(".", " . ", "@", " @ ").Replace(login)
}

// mailName makes of a name a user set plain words: letters, digits and
// single spaces, at most mailNameRunes, so that no name becomes a link or
// text that looks like the mail's own. Characters that show nothing, such
// as the Hangul fillers, are dropped; "" where no letter or digit is left.
func mailName(s string) string {
	visible := false
	words := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		switch {
		case unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector):
			return -1
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			visible = true
			return r
		case unicode.In(r, unicode.Mn, unicode.Mc):
			return r
		}
		return ' '
	}, mail.OneLine(s, mailValueRunes))), " ")
	if !visible {
		return ""
	}
	if r := []rune(words); len(r) > mailNameRunes {
		words = strings.TrimSpace(string(r[:mailNameRunes]))
	}
	return words
}
