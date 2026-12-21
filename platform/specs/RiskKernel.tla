---------------------------- MODULE RiskKernel ----------------------------
EXTENDS Integers, FiniteSets

CONSTANTS
  Capital,
  TotalRisk,
  TrancheRisk,
  MaxTranches,
  CumulativeLoss,
  BTCMaxLeverage,
  ETHMaxLeverage

VARIABLES
  openRisk,
  tranches,
  equity,
  decision,
  lastRisk,
  lastNotional,
  lastInstrument

vars == <<openRisk, tranches, equity, decision, lastRisk, lastNotional, lastInstrument>>

Instruments == {"BTCUSDT", "ETHUSDT"}
Leverage == [i \in Instruments |-> IF i = "BTCUSDT" THEN BTCMaxLeverage ELSE ETHMaxLeverage]
MaxNotional(i) == Capital * Leverage[i]
EquityFloor == Capital - CumulativeLoss

\* Finite boundary choices leave the model checkable while covering each
\* comparison used by ApproveTranche.
RiskChoices == {0, 1, TrancheRisk - 1, TrancheRisk, TrancheRisk + 1}
NotionalChoices(i) == {0, MaxNotional(i) - 1, MaxNotional(i), MaxNotional(i) + 1}
EquityChoices == {0, EquityFloor, EquityFloor + 1, Capital}

Init ==
  /\ openRisk = 0
  /\ tranches = 0
  /\ equity = Capital
  /\ decision = "none"
  /\ lastRisk = 0
  /\ lastNotional = 0
  /\ lastInstrument = "none"

CanApprove(i, r, n, e) ==
  /\ i \in Instruments
  /\ r > 0
  /\ r <= TrancheRisk
  /\ n <= MaxNotional(i)
  /\ tranches < MaxTranches
  /\ openRisk + r <= TotalRisk
  /\ e > EquityFloor

Request(i, r, n, e) ==
  /\ i \in Instruments
  /\ r \in RiskChoices
  /\ n \in NotionalChoices(i)
  /\ e \in EquityChoices
  /\ IF CanApprove(i, r, n, e)
     THEN
       /\ decision' = "approved"
       /\ openRisk' = openRisk + r
       /\ tranches' = tranches + 1
       /\ equity' = e
       /\ lastRisk' = r
       /\ lastNotional' = n
       /\ lastInstrument' = i
     ELSE
       /\ decision' = IF e <= EquityFloor THEN "halted" ELSE "rejected"
       /\ openRisk' = openRisk
       /\ tranches' = tranches
       /\ equity' = e
       /\ lastRisk' = r
       /\ lastNotional' = n
       /\ lastInstrument' = i

Next ==
  \E i \in Instruments:
    \E r \in RiskChoices:
      \E n \in NotionalChoices(i):
        \E e \in EquityChoices:
          Request(i, r, n, e)

Spec == Init /\ [][Next]_vars

TypeOK ==
  /\ openRisk \in 0..TotalRisk
  /\ tranches \in 0..MaxTranches
  /\ equity \in 0..Capital
  /\ decision \in {"none", "approved", "rejected", "halted"}
  /\ lastRisk \in RiskChoices
  /\ lastInstrument \in Instruments \cup {"none"}

RiskBound == openRisk <= TotalRisk
TrancheBound == tranches <= MaxTranches

ApprovalSafety ==
  decision = "approved" =>
    /\ lastRisk <= TrancheRisk
    /\ lastNotional <= MaxNotional(lastInstrument)
    /\ equity > EquityFloor
    /\ tranches <= MaxTranches
    /\ openRisk <= TotalRisk

=============================================================================
