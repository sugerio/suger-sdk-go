// Regression tests: enum values the Suger API returns must decode.
//
// Hand-written (not generated). Each case is a value the API serves that an
// earlier SDK release rejected:
//   - TimeUnit QUARTER / WEEK on a commit dimension (suger-sdk-python#7)
//   - GcpPeriodDurationUnit QUARTERLY_PERIOD on a GCP private offer's fixed price (suger-sdk-python#8)
//   - WorkloadProduct.productType SAAS on GCP products (suger-sdk-python#6)

package suger

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	suger "github.com/sugerio/suger-sdk-go"
)

func commitJSON(unit string) string {
	return `{"key":"commit","name":"Quarterly commit","rate":0.01,"timeUnit":"` + unit + `","length":1}`
}

func TestCommitDimensionAcceptsEveryTimeUnit(t *testing.T) {
	for _, unit := range []string{"DAY", "WEEK", "MONTH", "QUARTER", "YEAR"} {
		t.Run(unit, func(t *testing.T) {
			var dim suger.CommitDimension
			require.NoError(t, json.Unmarshal([]byte(commitJSON(unit)), &dim))
			require.Equal(t, suger.TimeUnit(unit), dim.GetTimeUnit())
		})
	}
}

func TestOfferWithQuarterlyCommitDecodes(t *testing.T) {
	var offer suger.WorkloadOffer
	body := `{"id":"offer-1","partner":"GCP","info":{"commits":[` + commitJSON("QUARTER") + `]}}`
	require.NoError(t, json.Unmarshal([]byte(body), &offer))
	require.Equal(t, suger.TimeUnit("QUARTER"), offer.GetInfo().Commits[0].GetTimeUnit())
}

func TestEntitlementWithQuarterlyCommitDecodes(t *testing.T) {
	var entitlement suger.WorkloadEntitlement
	body := `{"id":"ent-1","partner":"GCP","info":{"commits":[` + commitJSON("QUARTER") + `]}}`
	require.NoError(t, json.Unmarshal([]byte(body), &entitlement))
	require.Equal(t, suger.TimeUnit("QUARTER"), entitlement.GetInfo().Commits[0].GetTimeUnit())
}

func TestGcpOfferWithQuarterlyFixedPriceDecodes(t *testing.T) {
	var offer suger.WorkloadOffer
	body := `{"id":"offer-2","partner":"GCP","info":{"gcpPrivateOffer":{"priceModel":` +
		`{"fixedPrice":{"period":{"count":1,"unit":"QUARTERLY_PERIOD"}}}}}}`
	require.NoError(t, json.Unmarshal([]byte(body), &offer))
	period := offer.GetInfo().GcpPrivateOffer.GetPriceModel().FixedPrice.GetPeriod()
	require.Equal(t, "QUARTERLY_PERIOD", string(period.GetUnit()))
}

func TestGcpSaasProductTypeDecodes(t *testing.T) {
	var product suger.WorkloadProduct
	require.NoError(t, json.Unmarshal([]byte(`{"id":"product-1","productType":"SAAS"}`), &product))
	require.Equal(t, "SAAS", product.GetProductType())
}
