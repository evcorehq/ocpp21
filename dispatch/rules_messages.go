package dispatch

import (
	"slices"

	"github.com/evcorehq/ocpp21messages/setdisplaymessage"
	types "github.com/evcorehq/ocpp21types"
)

// displayRules are the rules for a message that the Charging Station shows.
func displayRules() []rule[setdisplaymessage.Request] {
	return contentRules("message", "O01.FR.17 and O02.FR.12", func(
		request setdisplaymessage.Request,
	) []types.MessageContentType {
		return append(
			request.Message().MessageExtra(), request.Message().Message(),
		)
	})
}

// contentRules are the rules for the texts that contentsOf returns. field names
// them, and source gives the rule for their language.
func contentRules[T any](
	field, source string, contentsOf func(value T) []types.MessageContentType,
) []rule[T] {
	return []rule[T]{
		{
			func(value T) bool {
				return slices.ContainsFunc(contentsOf(value), hasNoLanguageTag)
			},
			field + ".language: must be a language tag of RFC 5646 (" +
				source + ")",
		},
		{
			func(value T) bool {
				return slices.ContainsFunc(contentsOf(value), hasNoURI)
			},
			field + ".content: must be a URI for format URI (Enumerations, " +
				"section 3.60)",
		},
	}
}

// infoRules are the rules for the languages and the personal message of the
// idTokenInfos that infosOf returns.
func infoRules[T any](
	infosOf func(value T) []types.IdTokenInfoType,
) []rule[T] {
	return append(
		contentRules("idTokenInfo.personalMessage", "C01.FR.17",
			func(value T) []types.MessageContentType {
				return personalMessages(infosOf(value))
			},
		),
		rule[T]{
			func(value T) bool {
				return slices.ContainsFunc(infosOf(value), hasOtherLanguage)
			},
			"idTokenInfo.language1 and language2: must be language tags of " +
				"RFC 5646 (C01.FR.17)",
		},
	)
}

// personalMessages returns the personal messages of the idTokenInfos.
func personalMessages(
	infos []types.IdTokenInfoType,
) []types.MessageContentType {
	messages := make([]types.MessageContentType, none, len(infos))

	for _, info := range infos {
		messages = append(messages, oneOrNone(info.PersonalMessage())...)
	}

	return messages
}

// oneOrNone returns the values that an optional field has.
func oneOrNone[T any](value *T) []T {
	if value == nil {
		return nil
	}

	return []T{*value}
}

// hasOtherLanguage reports whether a language of the idTokenInfo is no language
// tag.
func hasOtherLanguage(info types.IdTokenInfoType) bool {
	return slices.ContainsFunc(
		append(oneOrNone(info.Language1()), oneOrNone(info.Language2())...),
		isNoLanguageTag,
	)
}

// hasNoLanguageTag reports whether the language of the message is no language
// tag. The language is optional.
func hasNoLanguageTag(message types.MessageContentType) bool {
	return slices.ContainsFunc(
		oneOrNone(message.Language()), isNoLanguageTag,
	)
}

// isNoLanguageTag reports whether the language is no language tag.
func isNoLanguageTag(language types.String8) bool {
	return !languageTag.MatchString(language.Value())
}

// hasNoURI reports whether the message must have a URI, and has none.
func hasNoURI(message types.MessageContentType) bool {
	return message.Format() == types.MessageFormatEnumTypeURI &&
		!isURI(message.Content().Value())
}
