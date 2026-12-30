# QM01.1 mathematical and simulation contract

## Information set and controls

Let H be 14,400,000 ms. Synthetic clocks start at 2024-01-01 UTC after 300 days
of warm-up. Each world spans 240 four-hour bars. Bar i closes at start+(i+1)H−1
and is available one millisecond later. An order decided on that bar is eligible
at start+(i+d)H, d in {1,2}. The opening quote follows the decision in event
order at the same clock reading for d=1. All symbols reach the open before
intrabar stops or closing marks. Intrabar stop times remain null within the
known bar interval. Missing bars are retained with a carried valuation and
missing flag. They invalidate signal history and pending actions. No interpolation.
We require a fresh contiguous warm-up after a gap. Late or unknown historical
availability is not assigned a synthetic timestamp.

The adjacent-count test uses C_ab = sum_i I(s_i=a,s_(i+1)=b) V_i V_(i+1)
I(t_(i+1)−t_i = H). V includes observed validity, valid state and availability
in the event interval. Transition probabilities are (C_ab+0.5)/(sum_b C_ab+1.5).
No HMM was fitted. The old evidence retains the original faulty whole-mask check.

Independent state functions use EMA with smoothing 2/(n+1), lagged percentage
slope and ATR as the last 14 mean true ranges. The daily and intraday encodings
use distinct confirmation features and trend clocks. The exact policy stays in
the pinned private export. Its gates use the same capital, leverage, minimums,
daily entry limit, cooldown and loss envelope in A0, A1 and both B factors.
A missing permission state cannot manufacture an eligible entry. A future state
provider cannot override the ledger or execution layer.

## Bookkeeping and counterfactuals

For signed fill u at reference p, execution price x=p(1+sign(u)s),
commission f=c|ux|. Cash K changes by −ux−f and position q by u.
Net equity W=K+sum(qm) at marked prices m. Slippage u(x−p) is already inside W.
A1 independently updates W using old quantities times mark changes plus
sum[u(m−x)−f]. Equal actions must give equal wealth. The old error concerns risk
classification, not an extra deduction from cash.

For each tranche with signed remaining quantity q, initial mark e, original stop
s0 and current stop s, retain the original per-unit R=|e−s0|. Initial exposure
on remaining units is |q|R. A0 uses D=|q(e−s)|. A1 reports downside
L=max(q(e−s),0) and locked gross gain G=max(q(s−e),0). D=L+G.
Protection distance is |q(m−s)|. A gap can defeat nominal protection.
Costs stay separate. A1 carries an identical event and fill tape. B_risk changes
only risk feedback. B_R changes only the moving take-profit denominator to
the original stop distance. B applies both. No other ladder threshold changes.
C0_cash remains flat. C0_hold buys the smallest qualifying lot of each asset,
keeps it until terminal liquidation and pays simulated costs. It can be leveraged
and lacks strategy protection. Its breach column is not a safety test.

Resting protection fills at the worse of the stop and opening quote plus adverse
slippage. Replacement rejection retains prior protection. Failed initial
protection flattens immediately. Failed market actions leave the position
unchanged. Reductions never reverse. The terminal close is forced at the final
observable mark plus costs. This is a synthetic boundary convention. There is
no order book, funding, margin liquidation model or intrabar equity sampling.
A carry-forward valuation is tagged missing. Signals use no values after their
own timestamp. The model assumes correct local and simulated venue inventories.

## Evaluation

World returns are r_i=W_i/W_(i−1)−1 after fills and costs, including the initial
capital and terminal liquidation. Tail loss is max(0,−mean of the smallest
ceil(0.05 n) returns). VaR is the corresponding final order statistic floored
at zero. Drawdown is max_i(1−W_i/max_(j≤i)W_j). A breach flags any closing
downside or session drawdown over the contemporaneous limit. Signed capture
is sum of prior exposure signs times next raw price returns divided by the sum
of absolute raw returns over valid asset intervals. This direction statistic
does not measure profitability.

Four regimes use independent seed families and shared market realizations across
arms. E02 per family has 2 unused TRAIN, 2 unused VALID and 12 SEALED worlds.
E03 uses 16 new draws per regime and four equally assigned stress cells.
Base fee and adverse slippage are 5 and 2 basis points. Stressed costs are 10
and 15 basis points. Execution stress delays by a second bar and uses 12 percent
independent rejection draws for market, initial protection and replacement.
These are model assumptions. Seeds and exact settings are in frozen.json.
Pilot IDs are excluded. Paired 95 percent intervals resample complete sealed
world differences 10,000 times, fixed seed 510311. All worlds including inactive
and losing ones remain. Report both panels separately. The candidate requires
a positive lower bound versus A1 with no worse mean drawdown, tail loss or breach
rate in both. A synthetic pass cannot promote a strategy.
