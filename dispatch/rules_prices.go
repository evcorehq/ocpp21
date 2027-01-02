package dispatch

import (
	"slices"

	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
	types "github.com/evcorehq/ocpp21types"
)

// defaultTariffRules are the rules for the default tariff of an EVSE.
func defaultTariffRules() []rule[setdefaulttariff.Request] {
	return tariffRules(func(
		request setdefaulttariff.Request,
	) []types.TariffType {
		return []types.TariffType{request.Tariff()}
	})
}

// changedTariffRules are the rules for the new tariff of a transaction.
func changedTariffRules() []rule[changetransactiontariff.Request] {
	return tariffRules(func(
		request changetransactiontariff.Request,
	) []types.TariffType {
		return []types.TariffType{request.Tariff()}
	})
}

// tariffRules are the rules for the currency and the description of the tariffs
// that tariffsOf returns.
func tariffRules[T any](
	tariffsOf func(value T) []types.TariffType,
) []rule[T] {
	return append(
		contentRules("tariff.description", "Datatypes, section 2.66",
			func(value T) []types.MessageContentType {
				return descriptions(tariffsOf(value))
			},
		),
		rule[T]{
			func(value T) bool {
				return slices.ContainsFunc(
					tariffsOf(value),
					func(tariff types.TariffType) bool {
						return isNoCurrency(tariff.Currency())
					},
				)
			},
			"tariff.currency: must be a currency code of ISO 4217 " +
				"(Datatypes, section 2.104)",
		},
	)
}

// descriptions returns the descriptions of the tariffs.
func descriptions(tariffs []types.TariffType) []types.MessageContentType {
	var texts []types.MessageContentType

	for _, tariff := range tariffs {
		texts = append(texts, tariff.Description()...)
	}

	return texts
}

// priceRules are the rules for the prices of a charging profile that the
// Charging Station gives to the EV (ISO 15118).
func priceRules() []rule[types.ChargingProfileType] {
	return []rule[types.ChargingProfileType]{
		{
			hasPrices(func(prices types.AbsolutePriceScheduleType) bool {
				return isNoCurrency(prices.Currency())
			}),
			"absolutePriceSchedule.currency: must be a currency code of " +
				"ISO 4217 (Datatypes, section 2.1)",
		},
		{
			hasPrices(func(prices types.AbsolutePriceScheduleType) bool {
				return isNoLanguageTag(prices.Language())
			}),
			"absolutePriceSchedule.language: must be a language code " +
				"(Datatypes, section 2.1)",
		},
		{
			hasPrices(func(prices types.AbsolutePriceScheduleType) bool {
				return !hasForm(urn, prices.PriceAlgorithm().Value())
			}),
			"absolutePriceSchedule.priceAlgorithm: must be a URN " +
				"(Datatypes, section 2.1)",
		},
		{
			hasSchedule(func(schedule types.ChargingScheduleType) bool {
				digest := schedule.DigestValue()

				return digest != nil && !isBase64(digest.Value())
			}),
			"digestValue: must be base64 encoded (Datatypes, section 2.19)",
		},
		{
			hasSchedule(func(schedule types.ChargingScheduleType) bool {
				return schedule.AbsolutePriceSchedule() != nil &&
					schedule.PriceLevelSchedule() != nil
			}),
			"absolutePriceSchedule and priceLevelSchedule: only one of them " +
				"must be set (K17.FR.19, K18.FR.07 and K19.FR.07)",
		},
	}
}

// hasPrices returns whether an absolutePriceSchedule of the profile is as
// asked.
func hasPrices(
	is func(prices types.AbsolutePriceScheduleType) bool,
) func(profile types.ChargingProfileType) bool {
	return hasSchedule(func(schedule types.ChargingScheduleType) bool {
		return slices.ContainsFunc(
			oneOrNone(schedule.AbsolutePriceSchedule()), is,
		)
	})
}

// isNoCurrency reports whether the currency has not the form of ISO 4217.
func isNoCurrency(currency types.String3) bool {
	return !currencyCode.MatchString(currency.Value())
}
