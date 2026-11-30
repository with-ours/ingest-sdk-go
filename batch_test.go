// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package oursprivacy_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/with-ours/ingest-sdk-go"
	"github.com/with-ours/ingest-sdk-go/internal/testutil"
	"github.com/with-ours/ingest-sdk-go/option"
)

func TestBatchNew(t *testing.T) {
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := oursprivacy.NewClient(
		option.WithBaseURL(baseURL),
	)
	_, err := client.Batch.New(context.TODO(), oursprivacy.BatchNewParams{
		Token: "P",
		Events: []oursprivacy.BatchNewParamsEvent{{
			DistinctID: "P",
			Event:      "P",
			DefaultProperties: oursprivacy.BatchNewParamsEventDefaultProperties{
				EfTransactionID:   oursprivacy.String("_ef_transaction_id"),
				ActiveDuration:    oursprivacy.Float(0),
				AdID:              oursprivacy.String("ad_id"),
				AdTouchAdID:       oursprivacy.String("ad_touch_ad_id"),
				AdTouchAdsetID:    oursprivacy.String("ad_touch_adset_id"),
				AdTouchCampaignID: oursprivacy.String("ad_touch_campaign_id"),
				AdTouchPlatform:   oursprivacy.String("ad_touch_platform"),
				AdTouchSource:     oursprivacy.String("ad_touch_source"),
				Adct:              oursprivacy.String("adct"),
				AdmitadUid:        oursprivacy.String("admitad_uid"),
				AdsetID:           oursprivacy.String("adset_id"),
				AffiliatlyV3:      oursprivacy.String("affiliatly_v3"),
				Alart:             oursprivacy.String("alart"),
				Aleid:             oursprivacy.String("aleid"),
				Axwrt:             oursprivacy.String("axwrt"),
				BasisCid:          oursprivacy.String("basis_cid"),
				BeeswaxAuctionID:  oursprivacy.String("beeswax_auction_id"),
				BrowserLanguage:   oursprivacy.String("browser_language"),
				BrowserName:       oursprivacy.String("browser_name"),
				BrowserVersion:    oursprivacy.String("browser_version"),
				CampaignID:        oursprivacy.String("campaign_id"),
				Clickid:           oursprivacy.String("clickid"),
				Clid:              oursprivacy.String("clid"),
				CPUArchitecture:   oursprivacy.String("cpu_architecture"),
				CurrentURL:        oursprivacy.String("current_url"),
				Dclid:             oursprivacy.String("dclid"),
				DeviceModel:       oursprivacy.String("device_model"),
				DeviceType:        oursprivacy.String("device_type"),
				DeviceVendor:      oursprivacy.String("device_vendor"),
				Duration:          oursprivacy.Float(0),
				Encoding:          oursprivacy.String("encoding"),
				EngineName:        oursprivacy.String("engine_name"),
				EngineVersion:     oursprivacy.String("engine_version"),
				Epik:              oursprivacy.String("epik"),
				Fbc:               oursprivacy.String("fbc"),
				Fbclid:            oursprivacy.String("fbclid"),
				Fbp:               oursprivacy.String("fbp"),
				Fv:                oursprivacy.Bool(true),
				GadCampaignid:     oursprivacy.String("gad_campaignid"),
				GadSource:         oursprivacy.String("gad_source"),
				Gbraid:            oursprivacy.String("gbraid"),
				GcRefID:           oursprivacy.String("gc_ref_id"),
				Gclid:             oursprivacy.String("gclid"),
				Graid:             oursprivacy.String("graid"),
				Grclid:            oursprivacy.String("grclid"),
				Host:              oursprivacy.String("host"),
				Iframe:            oursprivacy.Bool(true),
				ImRef:             oursprivacy.String("im_ref"),
				IP:                oursprivacy.String("ip"),
				Irclickid:         oursprivacy.String("irclickid"),
				IsBot: oursprivacy.BatchNewParamsEventDefaultPropertiesIsBotUnion{
					OfString: oursprivacy.String("string"),
				},
				KatalysOfferID:       oursprivacy.String("katalys_offer_id"),
				KatalysPublisherID:   oursprivacy.String("katalys_publisher_id"),
				KatalysTransactionID: oursprivacy.String("katalys_transaction_id"),
				LiFatID:              oursprivacy.String("li_fat_id"),
				Msclkid:              oursprivacy.String("msclkid"),
				Ndclid:               oursprivacy.String("ndclid"),
				NewS:                 oursprivacy.Bool(true),
				ObClickID:            oursprivacy.String("ob_click_id"),
				Oppref:               oursprivacy.String("oppref"),
				OsName:               oursprivacy.String("os_name"),
				OsVersion:            oursprivacy.String("os_version"),
				OursAd:               oursprivacy.String("ours_ad"),
				PageHash:             oursprivacy.Float(0),
				Pathname:             oursprivacy.String("pathname"),
				Qclid:                oursprivacy.String("qclid"),
				RdtCid:               oursprivacy.String("rdt_cid"),
				ReceivedAt:           oursprivacy.String("received_at"),
				Referrer:             oursprivacy.String("referrer"),
				ReferringDomain:      oursprivacy.String("referring_domain"),
				RenshuUid:            oursprivacy.String("renshu_uid"),
				Sacid:                oursprivacy.String("sacid"),
				Sccid:                oursprivacy.String("sccid"),
				ScreenHeight:         oursprivacy.Float(0),
				ScreenWidth:          oursprivacy.Float(0),
				SessionCount:         oursprivacy.Float(0),
				Sid:                  oursprivacy.String("sid"),
				Sr:                   oursprivacy.String("sr"),
				Title:                oursprivacy.String("title"),
				Ttclid:               oursprivacy.String("ttclid"),
				TtdImpressionID:      oursprivacy.String("ttd_impression_id"),
				Twclid:               oursprivacy.String("twclid"),
				Uafvl:                oursprivacy.String("uafvl"),
				UserAgent:            oursprivacy.String("user_agent"),
				UtmCampaign:          oursprivacy.String("utm_campaign"),
				UtmContent:           oursprivacy.String("utm_content"),
				UtmID:                oursprivacy.String("utm_id"),
				UtmMedium:            oursprivacy.String("utm_medium"),
				UtmName:              oursprivacy.String("utm_name"),
				UtmSource:            oursprivacy.String("utm_source"),
				UtmTerm:              oursprivacy.String("utm_term"),
				Version:              oursprivacy.String("version"),
				ViantClickID:         oursprivacy.String("viant_click_id"),
				ViantImpressionID:    oursprivacy.String("viant_impression_id"),
				Wbraid:               oursprivacy.String("wbraid"),
				Webview:              oursprivacy.Bool(true),
				Ylpcid:               oursprivacy.String("ylpcid"),
			},
			Email: oursprivacy.String("P"),
			EventProperties: map[string]oursprivacy.BatchNewParamsEventEventPropertyUnion{
				"foo": {
					OfString: oursprivacy.String("string"),
				},
			},
			ExternalID: oursprivacy.String("P"),
			IdentityContext: oursprivacy.BatchNewParamsEventIdentityContext{
				IP:        "ip",
				UserAgent: "userAgent",
			},
			Time:   oursprivacy.Float(0),
			UserID: oursprivacy.String("P"),
			UserProperties: oursprivacy.BatchNewParamsEventUserProperties{
				EfTransactionID:  oursprivacy.String("_ef_transaction_id"),
				AdID:             oursprivacy.String("ad_id"),
				Adct:             oursprivacy.String("adct"),
				AdmitadUid:       oursprivacy.String("admitad_uid"),
				AdsetID:          oursprivacy.String("adset_id"),
				AffiliatlyV3:     oursprivacy.String("affiliatly_v3"),
				Alart:            oursprivacy.String("alart"),
				Aleid:            oursprivacy.String("aleid"),
				Axwrt:            oursprivacy.String("axwrt"),
				BasisCid:         oursprivacy.String("basis_cid"),
				BeeswaxAuctionID: oursprivacy.String("beeswax_auction_id"),
				CampaignID:       oursprivacy.String("campaign_id"),
				City:             oursprivacy.String("city"),
				Clickid:          oursprivacy.String("clickid"),
				Clid:             oursprivacy.String("clid"),
				CompanyName:      oursprivacy.String("company_name"),
				Consent: map[string]oursprivacy.BatchNewParamsEventUserPropertiesConsentUnion{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				},
				Country: oursprivacy.String("country"),
				CustomProperties: map[string]oursprivacy.BatchNewParamsEventUserPropertiesCustomPropertyUnion{
					"foo": {
						OfString: oursprivacy.String("string"),
					},
				},
				DateOfBirth: oursprivacy.String("date_of_birth"),
				Dclid:       oursprivacy.String("dclid"),
				Email:       oursprivacy.String("email"),
				Epik:        oursprivacy.String("epik"),
				ExternalID:  oursprivacy.String("external_id"),
				Fbc:         oursprivacy.String("fbc"),
				Fbclid:      oursprivacy.String("fbclid"),
				Fbp:         oursprivacy.String("fbp"),
				FirstName:   oursprivacy.String("first_name"),
				GadSource:   oursprivacy.String("gad_source"),
				Gbraid:      oursprivacy.String("gbraid"),
				GcRefID:     oursprivacy.String("gc_ref_id"),
				Gclid:       oursprivacy.String("gclid"),
				Gender:      oursprivacy.String("gender"),
				Graid:       oursprivacy.String("graid"),
				Grclid:      oursprivacy.String("grclid"),
				ImRef:       oursprivacy.String("im_ref"),
				IP:          oursprivacy.String("ip"),
				Irclickid:   oursprivacy.String("irclickid"),
				IsBot: oursprivacy.BatchNewParamsEventUserPropertiesIsBotUnion{
					OfString: oursprivacy.String("string"),
				},
				JobTitle:             oursprivacy.String("job_title"),
				KatalysOfferID:       oursprivacy.String("katalys_offer_id"),
				KatalysPublisherID:   oursprivacy.String("katalys_publisher_id"),
				KatalysTransactionID: oursprivacy.String("katalys_transaction_id"),
				LastName:             oursprivacy.String("last_name"),
				LiFatID:              oursprivacy.String("li_fat_id"),
				Msclkid:              oursprivacy.String("msclkid"),
				Ndclid:               oursprivacy.String("ndclid"),
				ObClickID:            oursprivacy.String("ob_click_id"),
				Oppref:               oursprivacy.String("oppref"),
				PhoneNumber: oursprivacy.BatchNewParamsEventUserPropertiesPhoneNumberUnion{
					OfString: oursprivacy.String("string"),
				},
				Qclid:             oursprivacy.String("qclid"),
				RdtCid:            oursprivacy.String("rdt_cid"),
				Referrer:          oursprivacy.String("referrer"),
				ReferringDomain:   oursprivacy.String("referring_domain"),
				RenshuUid:         oursprivacy.String("renshu_uid"),
				Sacid:             oursprivacy.String("sacid"),
				Sccid:             oursprivacy.String("sccid"),
				Sid:               oursprivacy.String("sid"),
				State:             oursprivacy.String("state"),
				Ttclid:            oursprivacy.String("ttclid"),
				TtdImpressionID:   oursprivacy.String("ttd_impression_id"),
				Twclid:            oursprivacy.String("twclid"),
				UserAgent:         oursprivacy.String("user_agent"),
				UserAgentFullList: oursprivacy.String("user_agent_full_list"),
				UtmCampaign:       oursprivacy.String("utm_campaign"),
				UtmContent:        oursprivacy.String("utm_content"),
				UtmMedium:         oursprivacy.String("utm_medium"),
				UtmName:           oursprivacy.String("utm_name"),
				UtmSource:         oursprivacy.String("utm_source"),
				UtmTerm:           oursprivacy.String("utm_term"),
				ViantClickID:      oursprivacy.String("viant_click_id"),
				ViantImpressionID: oursprivacy.String("viant_impression_id"),
				Wbraid:            oursprivacy.String("wbraid"),
				Ylpcid:            oursprivacy.String("ylpcid"),
				Zip: oursprivacy.BatchNewParamsEventUserPropertiesZipUnion{
					OfString: oursprivacy.String("string"),
				},
			},
			VisitorID: oursprivacy.String("P"),
		}},
	})
	if err != nil {
		var apierr *oursprivacy.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
