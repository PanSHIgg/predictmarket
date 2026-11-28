import type { Market, MarketEvent } from "./types";

/**
 * Demo content for the in-browser mock backend.
 * Titles are fictional demo markets; wire shape mirrors the real deployment:
 * MockUSD collateral, 6-decimal minor units, cent ticks, fee rate 500 bps.
 */

const DOMAIN = {
  name: "PredictMarket CTF Exchange",
  version: "2",
  chainId: 31337,
  verifyingContract: "0x0000000000000000000000000000000000004031",
};

function market(partial: Partial<Market> & Pick<Market, "marketId" | "eventId" | "conditionId" | "yesTokenId" | "noTokenId" | "outcomeLabel">): Market {
  return {
    kind: "BINARY",
    outcomeIndex: 0,
    status: "OPEN",
    closesAt: "2026-12-31T23:59:00Z",
    tickSize: "0.01",
    sizeStep: "0.01",
    feeRateBps: 500,
    feeReceiver: "0x0000000000000000000000000000000000004050",
    signingDomain: DOMAIN,
    ...partial,
  };
}

function binaryEvent(
  eventId: string,
  title: string,
  yesPriceTick: number,
  closesAt: string,
  rules: string,
  status: MarketEvent["status"] = "OPEN",
): MarketEvent {
  const m = market({
    marketId: `${eventId}-yes`,
    eventId,
    conditionId: `0x${Array.from(eventId).map((c) => c.charCodeAt(0).toString(16).padStart(2, "0")).join("").padEnd(64, "0")}`,
    yesTokenId: "101",
    noTokenId: "102",
    outcomeLabel: "Yes",
    yesPriceTick,
    closesAt,
    status,
  });
  return {
    eventId,
    kind: "BINARY",
    title,
    rules,
    resolutionSource: "UMA Optimistic Oracle V2",
    status,
    closesAt,
    markets: [m],
  };
}

export const MOCK_EVENTS: MarketEvent[] = [
  binaryEvent(
    "btc150k",
    "Will Bitcoin close above $150,000 on Dec 31, 2026?",
    42,
    "2026-12-31T23:59:00Z",
    "Resolves YES if any major USD spot index prints a daily close strictly above $150,000 on the final day of 2026 (UTC). Otherwise resolves NO.",
  ),
  binaryEvent(
    "ethstaking",
    "Will a US ETH staking ETF be approved in 2026?",
    67,
    "2026-12-20T17:00:00Z",
    "Resolves YES if the SEC approves an exchange-traded fund permitting staking of Ether before the close date.",
  ),
  {
    eventId: "fivetrillion",
    kind: "NEGRISK",
    title: "First company to reach a $5 trillion market cap?",
    rules: "Resolves to the first company whose market capitalization closes at or above $5T USD. Mutually exclusive and exhaustive; exactly one outcome resolves YES.",
    resolutionSource: "UMA Optimistic Oracle V2 · NegRisk",
    status: "OPEN",
    closesAt: "2027-06-30T23:59:00Z",
    reportedOutcomes: 0,
    markets: [
      market({
        marketId: "fivetrillion-nvda",
        eventId: "fivetrillion",
        kind: "NEGRISK",
        conditionId: "0x00000000aa1100000000000000000000000000000000000000000000000001",
        yesTokenId: "201",
        noTokenId: "202",
        outcomeIndex: 0,
        outcomeLabel: "Nvidia",
        yesPriceTick: 48,
        closesAt: "2027-06-30T23:59:00Z",
      }),
      market({
        marketId: "fivetrillion-aapl",
        eventId: "fivetrillion",
        kind: "NEGRISK",
        conditionId: "0x00000000aa1100000000000000000000000000000000000000000000000002",
        yesTokenId: "203",
        noTokenId: "204",
        outcomeIndex: 1,
        outcomeLabel: "Apple",
        yesPriceTick: 27,
        closesAt: "2027-06-30T23:59:00Z",
      }),
      market({
        marketId: "fivetrillion-msft",
        eventId: "fivetrillion",
        kind: "NEGRISK",
        conditionId: "0x00000000aa1100000000000000000000000000000000000000000000000003",
        yesTokenId: "205",
        noTokenId: "206",
        outcomeIndex: 2,
        outcomeLabel: "Microsoft",
        yesPriceTick: 15,
        closesAt: "2027-06-30T23:59:00Z",
      }),
      market({
        marketId: "fivetrillion-other",
        eventId: "fivetrillion",
        kind: "NEGRISK",
        conditionId: "0x00000000aa1100000000000000000000000000000000000000000000000004",
        yesTokenId: "207",
        noTokenId: "208",
        outcomeIndex: 3,
        outcomeLabel: "Other",
        yesPriceTick: 10,
        closesAt: "2027-06-30T23:59:00Z",
      }),
    ],
  },
  binaryEvent(
    "fusion2027",
    "Will a commercial fusion plant deliver power to the grid before 2028?",
    8,
    "2027-12-31T23:59:00Z",
    "Resolves YES if a fusion reactor operated for commercial purposes exports at least 1 MWh of net electricity to a public grid before the close date.",
  ),
  binaryEvent(
    "artemis",
    "Did the crewed lunar flyby complete on schedule?",
    91,
    "2026-09-30T23:59:00Z",
    "Resolved YES after confirmation of splashdown within the mission window. This market is closed and awaiting final report.",
    "CLOSED",
  ),
];
