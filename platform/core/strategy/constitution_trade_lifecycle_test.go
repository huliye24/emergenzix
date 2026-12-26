package strategy

import (
	"math"
	"testing"
)

func TestConstitutionLifecycleCoreFlow(t *testing.T) {
	cases := []struct {
		name string
		in   ConstitutionLifecycleInput
		ws   ConstitutionLifecycleState
		wa   ConstitutionLifecycleAction
	}{
		{"entry admitted", ConstitutionLifecycleInput{State: LifecycleWait, Event: LifecycleEntryRequested, NewRiskAllowed: true, CapitalAuthority: CapitalAuthorityGranted}, LifecycleEntryPending, LifecycleActionSubmitEntry},
		{"entry blocked", ConstitutionLifecycleInput{State: LifecycleWait, Event: LifecycleEntryRequested, NewRiskAllowed: true, CapitalAuthority: CapitalAuthorityDenied}, LifecycleWait, LifecycleActionObserve},
		{"partial entry", ConstitutionLifecycleInput{State: LifecycleEntryPending, Event: LifecycleOrderPartial}, LifecycleProbeOpen, LifecycleActionWaitFill},
		{"unknown entry", ConstitutionLifecycleInput{State: LifecycleEntryPending, Event: LifecycleOrderUnknown}, LifecycleReconciling, LifecycleActionReconcileOnly},
		{"confirm requested", ConstitutionLifecycleInput{State: LifecycleProbeOpen, Event: LifecycleConfirmRequested}, LifecycleConfirmationPending, LifecycleActionSubmitConfirm},
		{"confirm filled", ConstitutionLifecycleInput{State: LifecycleConfirmationPending, Event: LifecycleOrderFilled, PositionQty: 1}, LifecycleConfirmedOpen, LifecycleActionObserve},
		{"profit trigger", ConstitutionLifecycleInput{State: LifecycleHold, Event: LifecycleProfitTrigger, PositionQty: 1}, LifecycleProfitManage, LifecycleActionManageProfit},
		{"exit requested", ConstitutionLifecycleInput{State: LifecycleHold, Event: LifecycleExitRequested, PositionQty: 1}, LifecycleExitPending, LifecycleActionSubmitExit},
		{"partial exit", ConstitutionLifecycleInput{State: LifecycleExitPending, Event: LifecycleOrderPartial, PositionQty: 1}, LifecycleExitPartial, LifecycleActionWaitFill},
		{"full exit", ConstitutionLifecycleInput{State: LifecycleExitPartial, Event: LifecycleOrderFilled, PositionQty: 0}, LifecycleFlat, LifecycleActionObserve},
		{"exit unknown", ConstitutionLifecycleInput{State: LifecycleExitPending, Event: LifecycleOrderUnknown}, LifecycleExitConfirmation, LifecycleActionReconcileOnly},
		{"exit reconcile flat", ConstitutionLifecycleInput{State: LifecycleExitConfirmation, Event: LifecycleReconcileCompleted, PositionQty: 0}, LifecycleFlat, LifecycleActionObserve},
		{"exit residual observe", ConstitutionLifecycleInput{State: LifecycleExitConfirmation, Event: LifecycleReconcileCompleted, PositionQty: 0.1}, LifecycleRecoveryObservation, LifecycleActionObserve},
		{"recovery blocks even authorized entry", ConstitutionLifecycleInput{State: LifecycleRecoveryObservation, Event: LifecycleEntryRequested, NewRiskAllowed: true, CapitalAuthority: CapitalAuthorityGranted}, LifecycleRecoveryObservation, LifecycleActionObserve},
		{"recovery complete", ConstitutionLifecycleInput{State: LifecycleRecoveryObservation, Event: LifecycleRecoveryComplete}, LifecycleWait, LifecycleActionObserve},
		{"risk veto", ConstitutionLifecycleInput{State: LifecycleHold, Event: LifecycleRiskVeto}, LifecycleHalted, LifecycleActionHalt},
		{"emergency de-risk", ConstitutionLifecycleInput{State: LifecycleHold, Event: LifecycleEmergencyRisk}, LifecycleEmergencyDeRisk, LifecycleActionSubmitEmergency},
		{"halt outranks emergency", ConstitutionLifecycleInput{State: LifecycleHalted, Event: LifecycleEmergencyRisk}, LifecycleHalted, LifecycleActionHalt},
		{"emergency filled flat", ConstitutionLifecycleInput{State: LifecycleEmergencyDeRisk, Event: LifecycleOrderFilled, PositionQty: 0}, LifecycleFlat, LifecycleActionObserve},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ConstitutionLifecycleTransition(tc.in)
			if err != nil {
				t.Fatal(err)
			}
			if got.State != tc.ws || got.Action != tc.wa {
				t.Fatalf("got %s/%s want %s/%s", got.State, got.Action, tc.ws, tc.wa)
			}
		})
	}
}

func TestConstitutionLifecyclePrioritiesAndRecovery(t *testing.T) {
	pr := func(a ConstitutionLifecycleAction) int { return ConstitutionLifecycleActionPriority(a) }
	if !(pr(LifecycleActionHalt) < pr(LifecycleActionSubmitEmergency) &&
		pr(LifecycleActionSubmitEmergency) < pr(LifecycleActionSubmitExit) &&
		pr(LifecycleActionSubmitExit) < pr(LifecycleActionManageProfit) &&
		pr(LifecycleActionManageProfit) < pr(LifecycleActionSubmitEntry)) {
		t.Fatal("action priority order wrong")
	}
	for _, st := range []ConstitutionLifecycleState{
		LifecycleEntryPending, LifecycleExitPending, LifecycleExitPartial,
		LifecycleRecoveryObservation, LifecycleSuspended, LifecycleReconciling, LifecycleEmergencyDeRisk, LifecycleHalted,
	} {
		for _, a := range ConstitutionLifecycleAllowedActions(st) {
			if a == LifecycleActionSubmitEntry {
				t.Fatalf("state %s allows new entry", st)
			}
		}
	}
	got, err := ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleRecoveryObservation, Event: LifecycleEntryRequested, NewRiskAllowed: true,
		CapitalAuthority: CapitalAuthorityGranted,
	})
	if err != nil || got.State != LifecycleRecoveryObservation || got.Action != LifecycleActionObserve {
		t.Fatalf("recovery observation allowed entry: %+v err=%v", got, err)
	}
	got, err = ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleRecoveryObservation, Event: LifecycleRecoveryComplete,
	})
	if err != nil || got.State != LifecycleWait {
		t.Fatalf("recovery completion did not return to WAIT: %+v err=%v", got, err)
	}
	got, err = ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleWait, Event: LifecycleEntryRequested, NewRiskAllowed: true,
		CapitalAuthority: CapitalAuthorityGranted,
	})
	if err != nil || got.State != LifecycleEntryPending || got.Action != LifecycleActionSubmitEntry {
		t.Fatalf("explicitly re-enabled entry rejected: %+v err=%v", got, err)
	}
	got, err = ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleWait, Event: LifecycleEntryRequested, NewRiskAllowed: true,
		CapitalAuthority: CapitalAuthorityDenied,
	})
	if err != nil || got.State != LifecycleWait || got.Action != LifecycleActionObserve {
		t.Fatalf("strategy request bypassed denied capital authority: %+v err=%v", got, err)
	}
}

func TestConstitutionLifecycleRejectsInvalidTransitions(t *testing.T) {
	if _, err := ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleWait, Event: LifecycleOrderFilled, PositionQty: 1,
	}); err == nil {
		t.Fatal("entry skipped from WAIT")
	}
	if _, err := ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleExitPending, Event: LifecycleProfitTrigger, PositionQty: 1,
	}); err == nil {
		t.Fatal("profit action allowed while exit pending")
	}
	if _, err := ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: LifecycleHold, Event: LifecycleExitRequested, PositionQty: math.NaN(),
	}); err == nil {
		t.Fatal("NaN position accepted")
	}
	if _, err := ConstitutionLifecycleTransition(ConstitutionLifecycleInput{
		State: "BAD", Event: LifecycleExitRequested,
	}); err == nil {
		t.Fatal("unknown state accepted")
	}
}
