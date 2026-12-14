# financedev

Developer-friendly & type-safe Go SDK specifically catered to leverage *financedev* API.


<!-- Start Summary [summary] -->
## Summary

Aries API: Brokerage API for developers and AI agents. Trade stocks, ETFs, options and prediction markets, with real-time market data, research data and a hosted MCP server.

Documentation: [finance.dev](https://finance.dev). Authentication: [OAuth2 guide](https://finance.dev/api-reference/oauth2/guide).
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [financedev](#financedev)
  * [SDK Installation](#sdk-installation)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Pagination](#pagination)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Server Selection](#server-selection)
  * [Custom HTTP Client](#custom-http-client)
  * [Special Types](#special-types)
* [WebSocket streaming](#websocket-streaming)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

To add the SDK as a dependency to your project:
```bash
go get github.com/Aries-financial-inc/finance-dev-go
```
<!-- End SDK Installation [installation] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
	if err != nil {
		log.Fatal(err)
	}
	if res.GetPositionsResponse != nil {
		// handle response
	}
}

```
<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name                                         | Type   | Scheme                         | Environment Variable                                                             |
| -------------------------------------------- | ------ | ------------------------------ | -------------------------------------------------------------------------------- |
| `ClientID`<br/>`ClientSecret`<br/>`TokenURL` | oauth2 | OAuth2 Client Credentials Flow | `FINANCEDEV_CLIENT_ID`<br/>`FINANCEDEV_CLIENT_SECRET`<br/>`FINANCEDEV_TOKEN_URL` |

You can configure it using the `WithSecurity` option when initializing the SDK client instance. For example:
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
	if err != nil {
		log.Fatal(err)
	}
	if res.GetPositionsResponse != nil {
		// handle response
	}
}

```
<!-- End Authentication [security] -->

<!-- Start Available Resources and Operations [operations] -->
## Available Resources and Operations

<details open>
<summary>Available methods</summary>

### [Accounts](docs/sdks/accounts/README.md)

* [GetPositions](docs/sdks/accounts/README.md#getpositions) - Get Account Positions
* [GetBalance](docs/sdks/accounts/README.md#getbalance) - Get Account Balance
* [Get](docs/sdks/accounts/README.md#get) - Get User Accounts

### [AlternativeData](docs/sdks/alternativedata/README.md)

* [GetBankBranches](docs/sdks/alternativedata/README.md#getbankbranches) - Get Bank Branch
* [GetCongressionalTrading](docs/sdks/alternativedata/README.md#getcongressionaltrading) - Get Congressional Trading
* [GetCovid19US](docs/sdks/alternativedata/README.md#getcovid19us) - Get COVID-19 US
* [GetEarningsCallLive](docs/sdks/alternativedata/README.md#getearningscalllive) - Get Earnings Call Live
* [GetEarningsQualityScore](docs/sdks/alternativedata/README.md#getearningsqualityscore) - Get Earnings Quality Score
* [GetCompanyEsg](docs/sdks/alternativedata/README.md#getcompanyesg) - Get Company ESG
* [GetFdaAdvisory](docs/sdks/alternativedata/README.md#getfdaadvisory) - Get FDA Advisory Committee Calendar
* [GetHistoricalEsg](docs/sdks/alternativedata/README.md#gethistoricalesg) - Get Historical ESG
* [GetInvestmentTheme](docs/sdks/alternativedata/README.md#getinvestmenttheme) - Get Investment Theme
* [GetLobbying](docs/sdks/alternativedata/README.md#getlobbying) - Get Lobbying
* [GetPresentation](docs/sdks/alternativedata/README.md#getpresentation) - Get Company Presentation
* [GetSocialSentiment](docs/sdks/alternativedata/README.md#getsocialsentiment) - Get Social Sentiment
* [GetSupplyChain](docs/sdks/alternativedata/README.md#getsupplychain) - Get Supply Chain
* [GetTranscripts](docs/sdks/alternativedata/README.md#gettranscripts) - Get Transcript by ID
* [ListTranscripts](docs/sdks/alternativedata/README.md#listtranscripts) - Get Transcripts List
* [GetUsaSpending](docs/sdks/alternativedata/README.md#getusaspending) - Get USA Spending
* [GetUsptoPatents](docs/sdks/alternativedata/README.md#getusptopatents) - Get USPTO Patent
* [GetVisaApplications](docs/sdks/alternativedata/README.md#getvisaapplications) - Get Visa Application (H1-B)

### [Analytics](docs/sdks/analytics/README.md)

* [GetInsights](docs/sdks/analytics/README.md#getinsights) - Get Analyst Insights
* [GetMarketBreadth](docs/sdks/analytics/README.md#getmarketbreadth) - Get Market Breadth
* [GetNetInflow](docs/sdks/analytics/README.md#getnetinflow) - Get Net Inflow
* [GetRatings](docs/sdks/analytics/README.md#getratings) - Get Analyst Ratings
* [GetSectorTickers](docs/sdks/analytics/README.md#getsectortickers) - Get Sector Tickers
* [GetSectorWiseChange](docs/sdks/analytics/README.md#getsectorwisechange) - Get Sector-wise Change
* [GetTopGainers](docs/sdks/analytics/README.md#gettopgainers) - Get Top Gaining Stocks
* [GetTopLosers](docs/sdks/analytics/README.md#gettoplosers) - Get Top Losing Stocks
* [GetTopActive](docs/sdks/analytics/README.md#gettopactive) - Get Most Active Stocks
* [GetOptionsEtfsTopVolume](docs/sdks/analytics/README.md#getoptionsetfstopvolume) - Get Top ETF Options by Volume
* [GetOptionsStocksTopGainers](docs/sdks/analytics/README.md#getoptionsstockstopgainers) - Get Top Stock Options by Gains
* [GetTopVolumeOptions](docs/sdks/analytics/README.md#gettopvolumeoptions) - Get Top Stock Options by Volume
* [ScreenStocks](docs/sdks/analytics/README.md#screenstocks) - Stock Screener

### [Calendar](docs/sdks/calendar/README.md)

* [GetConferenceCalls](docs/sdks/calendar/README.md#getconferencecalls) - Get Conference Calls
* [GetEarnings](docs/sdks/calendar/README.md#getearnings) - Get Earnings Calendar
* [GetEconomics](docs/sdks/calendar/README.md#geteconomics) - Get Economics Calendar
* [GetHistorical](docs/sdks/calendar/README.md#gethistorical) - Get Historical Economic Data
* [GetMergersAndAcquisitions](docs/sdks/calendar/README.md#getmergersandacquisitions) - Get Mergers & Acquisitions

### [Chart](docs/sdks/chart/README.md)

* [GetConfig](docs/sdks/chart/README.md#getconfig) - Get Chart Configuration
* [GetHistory](docs/sdks/chart/README.md#gethistory) - Get Historical Chart Data
* [GetQuotes](docs/sdks/chart/README.md#getquotes) - Get Real-Time Quotes
* [Search](docs/sdks/chart/README.md#search) - Search Symbols
* [GetSymbolInfo](docs/sdks/chart/README.md#getsymbolinfo) - Get Symbol Information
* [GetTickBased](docs/sdks/chart/README.md#gettickbased) - Get Tick-Based Chart Data
* [GetTime](docs/sdks/chart/README.md#gettime) - Get Server Time

### [Company](docs/sdks/company/README.md)

* [GetExecutives](docs/sdks/company/README.md#getexecutives) - Get Company Executives
* [GetMetrics](docs/sdks/company/README.md#getmetrics) - Get Company Financial Metrics
* [GetPeers](docs/sdks/company/README.md#getpeers) - Get Company Peers
* [GetProfile](docs/sdks/company/README.md#getprofile) - Get Company Profile

### [CorporateActions](docs/sdks/corporateactions/README.md)

* [GetDividends](docs/sdks/corporateactions/README.md#getdividends) - Get Dividend History
* [GetIpoCalendar](docs/sdks/corporateactions/README.md#getipocalendar) - Get IPO Calendar
* [GetSpinoffs](docs/sdks/corporateactions/README.md#getspinoffs) - Get Corporate Spinoffs
* [GetTenderOffers](docs/sdks/corporateactions/README.md#gettenderoffers) - Get Tender Offers
* [GetSplits](docs/sdks/corporateactions/README.md#getsplits) - Get Stock Split History

### [Economy](docs/sdks/economy/README.md)

* [GetInflation](docs/sdks/economy/README.md#getinflation) - Get Latest Inflation Data
* [GetInflationExpectations](docs/sdks/economy/README.md#getinflationexpectations) - Get Latest Inflation Expectations
* [GetTreasuryYields](docs/sdks/economy/README.md#gettreasuryyields) - Get Latest Treasury Yields

### [Estimates](docs/sdks/estimates/README.md)

* [GetEarningsSurprises](docs/sdks/estimates/README.md#getearningssurprises) - Get Earnings Surprises
* [GetEbit](docs/sdks/estimates/README.md#getebit) - Get EBIT Estimates
* [GetEbitda](docs/sdks/estimates/README.md#getebitda) - Get EBITDA Estimates
* [GetEps](docs/sdks/estimates/README.md#geteps) - Get EPS Estimates
* [GetPriceTarget](docs/sdks/estimates/README.md#getpricetarget) - Get Analyst Price Targets
* [GetRevenue](docs/sdks/estimates/README.md#getrevenue) - Get Revenue Estimates
* [GetUpgradesDowngrades](docs/sdks/estimates/README.md#getupgradesdowngrades) - Get Analyst Upgrades & Downgrades

### [Etf](docs/sdks/etf/README.md)

* [GetCountryAllocation](docs/sdks/etf/README.md#getcountryallocation) - Get ETF Country Allocation
* [GetHoldings](docs/sdks/etf/README.md#getholdings) - Get ETF Holdings
* [GetProfile](docs/sdks/etf/README.md#getprofile) - Get ETF Profile
* [GetSectorAllocation](docs/sdks/etf/README.md#getsectorallocation) - Get ETF Sector Allocation

### [Filings](docs/sdks/filings/README.md)

* [GetSec](docs/sdks/filings/README.md#getsec) - Get SEC Filings
* [GetSimilarityIndex](docs/sdks/filings/README.md#getsimilarityindex) - Get Filings Similarity Index

### [Financials](docs/sdks/financials/README.md)

* [GetCashFlowStatements](docs/sdks/financials/README.md#getcashflowstatements) - Get Cash Flow Statements
* [GetIncomeStatements](docs/sdks/financials/README.md#getincomestatements) - Get Income Statements
* [GetRatios](docs/sdks/financials/README.md#getratios) - Get Financial Ratios
* [GetReported](docs/sdks/financials/README.md#getreported) - Get Reported Financials
* [GetRevenueBreakdown](docs/sdks/financials/README.md#getrevenuebreakdown) - Get Revenue Breakdown
* [GetShortInterest](docs/sdks/financials/README.md#getshortinterest) - Get Short Interest Data
* [GetShortVolume](docs/sdks/financials/README.md#getshortvolume) - Get Short Volume Data
* [GetStatements](docs/sdks/financials/README.md#getstatements) - Get Financial Statements

### [Indices](docs/sdks/indices/README.md)

* [GetBar](docs/sdks/indices/README.md#getbar) - Get Index Bar Data
* [GetBars](docs/sdks/indices/README.md#getbars) - Get Index Bars Data
* [ListByGroup](docs/sdks/indices/README.md#listbygroup) - Get Indices By Group
* [GetChartBars](docs/sdks/indices/README.md#getchartbars) - Get Index Chart Data
* [GetGroups](docs/sdks/indices/README.md#getgroups) - Get Index Groups
* [List](docs/sdks/indices/README.md#list) - Get Index List
* [GetRealtimeValues](docs/sdks/indices/README.md#getrealtimevalues) - Get Realtime Indices Values
* [Search](docs/sdks/indices/README.md#search) - Search Indices

### [Logos](docs/sdks/logos/README.md)

* [Search](docs/sdks/logos/README.md#search) - Search Company Logos
* [Sync](docs/sdks/logos/README.md#sync) - Sync Company Logos

### [Market](docs/sdks/market/README.md)

* [GetEtbList](docs/sdks/market/README.md#getetblist) - Get Easy-to-Borrow List
* [SearchEtbSymbols](docs/sdks/market/README.md#searchetbsymbols) - Search Easy-to-Borrow Symbols
* [GetHolidays](docs/sdks/market/README.md#getholidays) - Get Market Holidays
* [GetStatus](docs/sdks/market/README.md#getstatus) - Get Market Status
* [GetEquityDetails](docs/sdks/market/README.md#getequitydetails) - Get equity details
* [GetOptionDetails](docs/sdks/market/README.md#getoptiondetails) - Get option details
* [Search](docs/sdks/market/README.md#search) - Search Symbols

### [News](docs/sdks/news/README.md)

* [Get](docs/sdks/news/README.md#get) - Get Market News
* [GetSentiment](docs/sdks/news/README.md#getsentiment) - Get News Sentiment
* [GetByID](docs/sdks/news/README.md#getbyid) - Get News by ID

### [Options](docs/sdks/options/README.md)

* [GetActivity](docs/sdks/options/README.md#getactivity) - Get Options Activity
* [GetLastTrade](docs/sdks/options/README.md#getlasttrade) - Get Options Last Trade
* [GetOpenClose](docs/sdks/options/README.md#getopenclose) - Get Option Open/Close Data
* [GetPreviousDay](docs/sdks/options/README.md#getpreviousday) - Get Previous Day Option Data
* [GetQuotes](docs/sdks/options/README.md#getquotes) - Get Options Quotes
* [GetChainSnapshot](docs/sdks/options/README.md#getchainsnapshot) - Get option chain snapshot
* [GetContractSnapshot](docs/sdks/options/README.md#getcontractsnapshot) - Get option contract snapshot
* [GetTrades](docs/sdks/options/README.md#gettrades) - Get Options Trades
* [GetUnusualActivity](docs/sdks/options/README.md#getunusualactivity) - Get Options Unusual Activity by Symbol
* [ListContracts](docs/sdks/options/README.md#listcontracts) - Get Options Contract Symbols
* [ListExpiryDates](docs/sdks/options/README.md#listexpirydates) - Get Options Expiry Dates

### [Orders](docs/sdks/orders/README.md)

* [Place](docs/sdks/orders/README.md#place) - Place an order
* [Cancel](docs/sdks/orders/README.md#cancel) - Cancel an order
* [Preview](docs/sdks/orders/README.md#preview) - Preview order
* [Replace](docs/sdks/orders/README.md#replace) - Replace an order
* [ListActive](docs/sdks/orders/README.md#listactive) - List active orders (v2)
* [ListHistory](docs/sdks/orders/README.md#listhistory) - List order history (v2)
* [PlaceAdvancedOrder](docs/sdks/orders/README.md#placeadvancedorder) - Place an advanced order

### [Ownership](docs/sdks/ownership/README.md)

* [Get](docs/sdks/ownership/README.md#get) - Get Institutional Ownership
* [GetInstitutionalPortfolio](docs/sdks/ownership/README.md#getinstitutionalportfolio) - Get Institutional Portfolio
* [GetData](docs/sdks/ownership/README.md#getdata) - Get Company Ownership Data
* [GetFund](docs/sdks/ownership/README.md#getfund) - Get Fund Ownership Data
* [GetInsiderTransactions](docs/sdks/ownership/README.md#getinsidertransactions) - Get Insider Transactions

### [Predictions.History](docs/sdks/history/README.md)

* [Get](docs/sdks/history/README.md#get) - Get historical ticks for a single symbol
* [BatchGet](docs/sdks/history/README.md#batchget) - Batch historical ticks for up to 5 symbols

### [Predictions.Markets](docs/sdks/markets/README.md)

* [GetBaseEvent](docs/sdks/markets/README.md#getbaseevent) - Get a base event with its events and each event's contracts
* [ListCategories](docs/sdks/markets/README.md#listcategories) - List prediction market categories
* [GetElectionMap](docs/sdks/markets/README.md#getelectionmap) - Get every race of an election cycle with its candidates' prices
* [GetEventContracts](docs/sdks/markets/README.md#geteventcontracts) - Get an event and all contracts under it
* [Search](docs/sdks/markets/README.md#search) - Search contracts, events or base events

### [Predictions.Orders](docs/sdks/predictionsorders/README.md)

* [List](docs/sdks/predictionsorders/README.md#list) - List current prediction orders
* [Place](docs/sdks/predictionsorders/README.md#place) - Place prediction order
* [ListHistory](docs/sdks/predictionsorders/README.md#listhistory) - List prediction order history
* [ListMassCancels](docs/sdks/predictionsorders/README.md#listmasscancels) - List prediction mass cancels
* [MassCancel](docs/sdks/predictionsorders/README.md#masscancel) - Mass cancel prediction orders
* [GetMassCancel](docs/sdks/predictionsorders/README.md#getmasscancel) - Get prediction mass cancel
* [GetOrder](docs/sdks/predictionsorders/README.md#getorder) - Get prediction order
* [Replace](docs/sdks/predictionsorders/README.md#replace) - Replace prediction order
* [Cancel](docs/sdks/predictionsorders/README.md#cancel) - Cancel prediction order

### [Signals](docs/sdks/signals/README.md)

* [GetBullBear](docs/sdks/signals/README.md#getbullbear) - Get Bull & Bear Analysis

### [Stocks](docs/sdks/stocks/README.md)

* [GetAggregates](docs/sdks/stocks/README.md#getaggregates) - Get Aggregate Bars
* [GetMarketSummary](docs/sdks/stocks/README.md#getmarketsummary) - Get Daily Market Summary
* [GetLastQuote](docs/sdks/stocks/README.md#getlastquote) - Get Last Quote (NBBO)
* [GetLastTrade](docs/sdks/stocks/README.md#getlasttrade) - Get Last Trade
* [GetOpenClose](docs/sdks/stocks/README.md#getopenclose) - Get Daily Ticker Summary
* [GetPreviousDay](docs/sdks/stocks/README.md#getpreviousday) - Get Previous Day Bar
* [GetQuotes](docs/sdks/stocks/README.md#getquotes) - Get Stock Quotes (NBBO)
* [GetSnapshot](docs/sdks/stocks/README.md#getsnapshot) - Get Full Market Snapshot
* [GetTrades](docs/sdks/stocks/README.md#gettrades) - Get Stock Trades
* [GetUnifiedSnapshot](docs/sdks/stocks/README.md#getunifiedsnapshot) - Get Unified Snapshot

### [TechnicalAnalysis](docs/sdks/technicalanalysis/README.md)

* [GetIndicator](docs/sdks/technicalanalysis/README.md#getindicator) - Get Technical Indicator Data
* [GetPatterns](docs/sdks/technicalanalysis/README.md#getpatterns) - Get Technical Patterns
* [GetSupportResistance](docs/sdks/technicalanalysis/README.md#getsupportresistance) - Get Support & Resistance Levels
* [GetAggregateIndicators](docs/sdks/technicalanalysis/README.md#getaggregateindicators) - Get Aggregate Technical Indicators

### [Users](docs/sdks/users/README.md)

* [GetInfo](docs/sdks/users/README.md#getinfo) - Get User Info

### [Watchlist](docs/sdks/watchlist/README.md)

* [List](docs/sdks/watchlist/README.md#list) - List Watchlists
* [Create](docs/sdks/watchlist/README.md#create) - Create Watchlist
* [ReplaceAll](docs/sdks/watchlist/README.md#replaceall) - Replace All Watchlists
* [Delete](docs/sdks/watchlist/README.md#delete) - Delete Watchlist
* [Get](docs/sdks/watchlist/README.md#get) - Get Watchlist
* [UpdateWatchlist](docs/sdks/watchlist/README.md#updatewatchlist) - Update Watchlist

</details>
<!-- End Available Resources and Operations [operations] -->

<!-- Start Pagination [pagination] -->
## Pagination

Some of the endpoints in this SDK support pagination. To use pagination, you make your SDK calls as usual, but the
returned response object will have a `Next` method that can be called to pull down the next group of results. If the
return value of `Next` is `nil`, then there are no more pages to be fetched.

Here's an example of one such pagination call:
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"github.com/Aries-financial-inc/finance-dev-go/models/operations"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Analytics.GetInsights(ctx, operations.GetAnalystInsightsRequest{})
	if err != nil {
		log.Fatal(err)
	}
	if res.AnalystInsightsResponse != nil {
		for {
			// handle items

			res, err = res.Next()

			if err != nil {
				// handle error
			}

			if res == nil {
				break
			}
		}
	}
}

```
<!-- End Pagination [pagination] -->

<!-- Start Retries [retries] -->
## Retries

Some of the endpoints in this SDK support retries. If you use the SDK without any configuration, it will fall back to the default retry strategy provided by the API. However, the default retry strategy can be overridden on a per-operation basis, or across the entire SDK.

To change the default retry strategy for a single API call, simply provide a `retry.Config` object to the call by using the `WithRetries` option:
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"github.com/Aries-financial-inc/finance-dev-go/retry"
	"log"
	"models/operations"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001", operations.WithRetries(
		retry.Config{
			Strategy: "backoff",
			Backoff: &retry.BackoffStrategy{
				InitialInterval: 1,
				MaxInterval:     50,
				Exponent:        1.1,
				MaxElapsedTime:  100,
			},
			RetryConnectionErrors: false,
		}))
	if err != nil {
		log.Fatal(err)
	}
	if res.GetPositionsResponse != nil {
		// handle response
	}
}

```

If you'd like to override the default retry strategy for all operations that support retries, you can use the `WithRetryConfig` option at SDK initialization:
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"github.com/Aries-financial-inc/finance-dev-go/retry"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithRetryConfig(
			retry.Config{
				Strategy: "backoff",
				Backoff: &retry.BackoffStrategy{
					InitialInterval: 1,
					MaxInterval:     50,
					Exponent:        1.1,
					MaxElapsedTime:  100,
				},
				RetryConnectionErrors: false,
			}),
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
	if err != nil {
		log.Fatal(err)
	}
	if res.GetPositionsResponse != nil {
		// handle response
	}
}

```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

Handling errors in this SDK should largely match your expectations. All operations return a response object or an error, they will never return both.

By Default, an API error will return `apierrors.APIError`. When custom error responses are specified for an operation, the SDK may also return their associated error. You can refer to respective *Errors* tables in SDK docs for more details on possible error types for each operation.

For example, the `GetPositions` function may return the following errors:

| Error Type                            | Status Code | Content Type     |
| ------------------------------------- | ----------- | ---------------- |
| apierrors.BadRequest                  | 400         | application/json |
| apierrors.Unauthorized                | 401         | application/json |
| apierrors.Forbidden                   | 403         | application/json |
| apierrors.NotFound                    | 404         | application/json |
| apierrors.InternalServerError         | 500         | application/json |
| apierrors.AuthenticationErrorEnvelope | 503         | application/json |
| apierrors.APIError                    | 4XX, 5XX    | \*/\*            |

### Example

```go
package main

import (
	"context"
	"errors"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/apierrors"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
	if err != nil {

		var e *apierrors.BadRequest
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.Unauthorized
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.Forbidden
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.NotFound
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.InternalServerError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.AuthenticationErrorEnvelope
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.APIError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}
	}
}

```
<!-- End Error Handling [errors] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Override Server URL Per-Client

The default server can be overridden globally using the `WithServerURL(serverURL string)` option when initializing the SDK client instance. For example:
```go
package main

import (
	"context"
	financedev "github.com/Aries-financial-inc/finance-dev-go"
	"github.com/Aries-financial-inc/finance-dev-go/models/components"
	"log"
	"os"
)

func main() {
	ctx := context.Background()

	s := financedev.New(
		financedev.WithServerURL("https://api.aries.com"),
		financedev.WithSecurity(components.Security{
			ClientID:     financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_ID")),
			ClientSecret: financedev.Pointer(os.Getenv("FINANCEDEV_CLIENT_SECRET")),
		}),
	)

	res, err := s.Accounts.GetPositions(ctx, "TEST-ACCOUNT-001")
	if err != nil {
		log.Fatal(err)
	}
	if res.GetPositionsResponse != nil {
		// handle response
	}
}

```
<!-- End Server Selection [server] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The Go SDK makes API calls that wrap an internal HTTP client. The requirements for the HTTP client are very simple. It must match this interface:

```go
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}
```

The built-in `net/http` client satisfies this interface and a default client based on the built-in is provided by default. To replace this default with a client of your own, you can implement this interface yourself or provide your own client configured as desired. Here's a simple example, which adds a client with a 30 second timeout.

```go
import (
	"net/http"
	"time"

	"github.com/Aries-financial-inc/finance-dev-go"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	sdkClient  = financedev.New(financedev.WithClient(httpClient))
)
```

This can be a convenient way to configure timeouts, cookies, proxies, custom headers, and other low-level configuration.
<!-- End Custom HTTP Client [http-client] -->

<!-- Start Special Types [types] -->
## Special Types

This SDK defines the following custom types to assist with marshalling and unmarshalling data.

### Date

`types.Date` is a wrapper around time.Time that allows for JSON marshaling a date string formatted as "2006-01-02".

#### Usage

```go
d1 := types.NewDate(time.Now()) // returns *types.Date

d2 := types.DateFromTime(time.Now()) // returns types.Date

d3, err := types.NewDateFromString("2019-01-01") // returns *types.Date, error

d4, err := types.DateFromString("2019-01-01") // returns types.Date, error

d5 := types.MustNewDateFromString("2019-01-01") // returns *types.Date and panics on error

d6 := types.MustDateFromString("2019-01-01") // returns types.Date and panics on error
```
<!-- End Special Types [types] -->

<!-- Placeholder for Future Speakeasy SDK Sections -->

# WebSocket streaming

`FinanceDev` exposes market, chart, and account WebSocket clients as
`sdk.WebSocket().Market`, `sdk.WebSocket().Chart`, and `sdk.WebSocket().Account`.
`Connect` authenticates before it returns; streams reconnect, re-authenticate,
and replay active subscriptions after transient failures. See the
[WebSocket guide](docs/websocket/README.md) for examples, token providers,
event semantics, and reconnect behavior.

```go
stream, err := sdk.WebSocket().Market.Connect(ctx, websocket.WithAccessToken(accessToken))
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

_, err = stream.Subscribe(ctx, websocket.MarketSubscription{
	Symbol:      "AAPL",
	QuoteFields: websocket.FieldSet{"bidPrice", "askPrice"},
})
if err != nil {
	log.Fatal(err)
}
for message, err := range stream.All(ctx) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message.Type, string(message.Payload))
}
```

Market field selectors use `websocket.AllFields` (sent as `"*"`) for all
fields. To combine Time & Sales with quotes and trades, set
`TimeAndSales: true`, `QuoteFields: websocket.AllFields`, and
`TradeFields: websocket.AllFields`; Time & Sales alone selects only that
stream.

# Development

## Maturity

This SDK is in beta, and there may be breaking changes between versions without a major version update. Therefore, we recommend pinning usage
to a specific package version. This way, you can install the same version each time without breaking changes unless you are intentionally
looking for the latest version.

## Contributions

While we value open-source contributions to this SDK, this library is generated programmatically. Any manual changes added to internal files will be overwritten on the next generation. 
We look forward to hearing your feedback. Feel free to open a PR or an issue with a proof of concept and we'll do our best to include it in a future release. 

### SDK Created by [Speakeasy](https://www.speakeasy.com/?utm_source=financedev&utm_campaign=go)
