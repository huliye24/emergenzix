package strategy

import (
	"errors"
	"math"
)

type ConstitutionLifecycleState string

const (
	LifecycleWait                ConstitutionLifecycleState = "WAIT"
	LifecycleEntryPending        ConstitutionLifecycleState = "ENTRY_PENDING"
	LifecycleProbeOpen           ConstitutionLifecycleState = "PROBE_OPEN"
	LifecycleConfirmationPending ConstitutionLifecycleState = "CONFIRMATION_PENDING"
	LifecycleConfirmedOpen       ConstitutionLifecycleState = "CONFIRMED_OPEN"
	LifecycleHold                ConstitutionLifecycleState = "HOLD"
	LifecycleProfitManage        ConstitutionLifecycleState = "PROFIT_MANAGE"
	LifecycleExitPending         ConstitutionLifecycleState = "EXIT_PENDING"
	LifecycleExitPartial         ConstitutionLifecycleState = "EXIT_PARTIAL"
	LifecycleExitConfirmation    ConstitutionLifecycleState = "EXIT_CONFIRMATION"
	LifecycleFlat                ConstitutionLifecycleState = "FLAT"
	LifecycleRecoveryObservation ConstitutionLifecycleState = "RECOVERY_OBSERVATION"
	LifecycleSuspended           ConstitutionLifecycleState = "SUSPENDED"
	LifecycleReconciling         ConstitutionLifecycleState = "RECONCILING"
	LifecycleEmergencyDeRisk     ConstitutionLifecycleState = "EMERGENCY_DE_RISK"
	LifecycleHalted              ConstitutionLifecycleState = "HALTED"
)

type ConstitutionLifecycleEvent string

const (
	LifecycleEntryRequested     ConstitutionLifecycleEvent = "ENTRY_REQUESTED"
	LifecycleOrderSubmitted     ConstitutionLifecycleEvent = "ORDER_SUBMITTED"
	LifecycleOrderPartial       ConstitutionLifecycleEvent = "ORDER_PARTIAL"
	LifecycleOrderFilled        ConstitutionLifecycleEvent = "ORDER_FILLED"
	LifecycleOrderUnknown       ConstitutionLifecycleEvent = "ORDER_UNKNOWN"
	LifecycleConfirmRequested   ConstitutionLifecycleEvent = "CONFIRM_REQUESTED"
	LifecycleProfitTrigger      ConstitutionLifecycleEvent = "PROFIT_TRIGGER"
	LifecycleExitRequested      ConstitutionLifecycleEvent = "EXIT_REQUESTED"
	LifecycleReconcileStarted   ConstitutionLifecycleEvent = "RECONCILE_STARTED"
	LifecycleReconcileCompleted ConstitutionLifecycleEvent = "RECONCILE_COMPLETED"
	LifecycleRecoveryStarted    ConstitutionLifecycleEvent = "RECOVERY_STARTED"
	LifecycleRecoveryComplete   ConstitutionLifecycleEvent = "RECOVERY_COMPLETE"
	LifecycleRiskVeto           ConstitutionLifecycleEvent = "RISK_VETO"
	LifecycleEmergencyRisk      ConstitutionLifecycleEvent = "EMERGENCY_DE_RISK"
	LifecycleSuspend            ConstitutionLifecycleEvent = "SUSPEND"
	LifecycleHalt               ConstitutionLifecycleEvent = "HALT"
)

type ConstitutionCapitalAuthority string

const (
	CapitalAuthorityDenied  ConstitutionCapitalAuthority = "DENIED"
	CapitalAuthorityGranted ConstitutionCapitalAuthority = "GRANTED"
	CapitalAuthorityUnknown ConstitutionCapitalAuthority = "UNKNOWN"
)

type ConstitutionLifecycleAction string

const (
	LifecycleActionNoop            ConstitutionLifecycleAction = "NOOP"
	LifecycleActionObserve         ConstitutionLifecycleAction = "OBSERVE"
	LifecycleActionWaitFill        ConstitutionLifecycleAction = "WAIT_FILL"
	LifecycleActionSubmitEntry     ConstitutionLifecycleAction = "SUBMIT_ENTRY"
	LifecycleActionSubmitConfirm   ConstitutionLifecycleAction = "SUBMIT_CONFIRM"
	LifecycleActionHold            ConstitutionLifecycleAction = "HOLD"
	LifecycleActionManageProfit    ConstitutionLifecycleAction = "MANAGE_PROFIT"
	LifecycleActionSubmitExit      ConstitutionLifecycleAction = "SUBMIT_EXIT"
	LifecycleActionSubmitEmergency ConstitutionLifecycleAction = "SUBMIT_EMERGENCY_REDUCE"
	LifecycleActionReconcileOnly   ConstitutionLifecycleAction = "RECONCILE_ONLY"
	LifecycleActionSuspend         ConstitutionLifecycleAction = "SUSPEND"
	LifecycleActionHalt            ConstitutionLifecycleAction = "HALT"
)

type ConstitutionLifecycleInput struct {
	State            ConstitutionLifecycleState
	Event            ConstitutionLifecycleEvent
	PositionQty      float64
	NewRiskAllowed   bool
	CapitalAuthority ConstitutionCapitalAuthority
}

type ConstitutionLifecycleResult struct {
	State          ConstitutionLifecycleState
	Action         ConstitutionLifecycleAction
	Reason         string
	NewRiskAllowed bool
}

var lifecycleStates = map[ConstitutionLifecycleState]struct{}{
	LifecycleWait: {}, LifecycleEntryPending: {}, LifecycleProbeOpen: {},
	LifecycleConfirmationPending: {}, LifecycleConfirmedOpen: {}, LifecycleHold: {},
	LifecycleProfitManage: {}, LifecycleExitPending: {}, LifecycleExitPartial: {},
	LifecycleExitConfirmation: {}, LifecycleFlat: {}, LifecycleRecoveryObservation: {},
	LifecycleSuspended: {}, LifecycleReconciling: {}, LifecycleEmergencyDeRisk: {},
	LifecycleHalted: {},
}

var lifecycleEvents = map[ConstitutionLifecycleEvent]struct{}{
	LifecycleEntryRequested: {}, LifecycleOrderSubmitted: {}, LifecycleOrderPartial: {},
	LifecycleOrderFilled: {}, LifecycleOrderUnknown: {}, LifecycleConfirmRequested: {},
	LifecycleProfitTrigger: {}, LifecycleExitRequested: {}, LifecycleReconcileStarted: {},
	LifecycleReconcileCompleted: {}, LifecycleRecoveryStarted: {}, LifecycleRecoveryComplete: {},
	LifecycleRiskVeto: {}, LifecycleEmergencyRisk: {}, LifecycleSuspend: {}, LifecycleHalt: {},
}

// ConstitutionLifecycleActionPriority defines precedence: safety/emergency and
// exit actions outrank profit/entry actions. Lower number is higher priority.
func ConstitutionLifecycleActionPriority(a ConstitutionLifecycleAction) int {
	switch a {
	case LifecycleActionHalt:
		return 0
	case LifecycleActionSubmitEmergency:
		return 10
	case LifecycleActionSubmitExit:
		return 20
	case LifecycleActionManageProfit:
		return 30
	case LifecycleActionSubmitConfirm:
		return 40
	case LifecycleActionSubmitEntry:
		return 50
	case LifecycleActionHold:
		return 60
	case LifecycleActionWaitFill:
		return 70
	case LifecycleActionReconcileOnly:
		return 80
	case LifecycleActionSuspend:
		return 90
	case LifecycleActionObserve:
		return 100
	default:
		return 110
	}
}

// ConstitutionLifecycleAllowedActions returns the actions permitted in a state.
// New-entry actions are never listed for pending, partial, exit, suspended,
// reconciling, emergency or halted states.
func ConstitutionLifecycleAllowedActions(state ConstitutionLifecycleState) []ConstitutionLifecycleAction {
	switch state {
	case LifecycleWait, LifecycleFlat:
		return []ConstitutionLifecycleAction{LifecycleActionObserve, LifecycleActionSubmitEntry, LifecycleActionHalt}
	case LifecycleRecoveryObservation:
		return []ConstitutionLifecycleAction{LifecycleActionObserve, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleEntryPending:
		return []ConstitutionLifecycleAction{LifecycleActionWaitFill, LifecycleActionReconcileOnly, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleProbeOpen:
		return []ConstitutionLifecycleAction{LifecycleActionObserve, LifecycleActionWaitFill, LifecycleActionSubmitConfirm, LifecycleActionManageProfit, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleConfirmationPending:
		return []ConstitutionLifecycleAction{LifecycleActionWaitFill, LifecycleActionObserve, LifecycleActionReconcileOnly, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleConfirmedOpen, LifecycleHold:
		return []ConstitutionLifecycleAction{LifecycleActionHold, LifecycleActionManageProfit, LifecycleActionSubmitExit, LifecycleActionSubmitEmergency, LifecycleActionHalt}
	case LifecycleProfitManage:
		return []ConstitutionLifecycleAction{LifecycleActionManageProfit, LifecycleActionSubmitExit, LifecycleActionSubmitEmergency, LifecycleActionHalt}
	case LifecycleExitPending, LifecycleExitPartial:
		return []ConstitutionLifecycleAction{LifecycleActionWaitFill, LifecycleActionReconcileOnly, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleExitConfirmation:
		return []ConstitutionLifecycleAction{LifecycleActionReconcileOnly, LifecycleActionObserve, LifecycleActionHalt}
	case LifecycleReconciling:
		return []ConstitutionLifecycleAction{LifecycleActionReconcileOnly, LifecycleActionObserve, LifecycleActionHalt}
	case LifecycleSuspended:
		return []ConstitutionLifecycleAction{LifecycleActionObserve, LifecycleActionSubmitExit, LifecycleActionHalt}
	case LifecycleEmergencyDeRisk:
		return []ConstitutionLifecycleAction{LifecycleActionSubmitEmergency, LifecycleActionReconcileOnly, LifecycleActionObserve, LifecycleActionHalt}
	case LifecycleHalted:
		return []ConstitutionLifecycleAction{LifecycleActionHalt}
	default:
		return nil
	}
}

// ConstitutionLifecycleTransition implements a deterministic state machine.
// Risk veto/halt outranks emergency de-risk; emergency outranks normal exit;
// exit/profit outrank entry. Pending/partial/unknown orders cannot open new
// risk. Unknown transitions return an explicit error.
func ConstitutionLifecycleTransition(in ConstitutionLifecycleInput) (ConstitutionLifecycleResult, error) {
	if _, ok := lifecycleStates[in.State]; !ok {
		return ConstitutionLifecycleResult{}, errors.New("unknown lifecycle state")
	}
	if _, ok := lifecycleEvents[in.Event]; !ok {
		return ConstitutionLifecycleResult{}, errors.New("unknown lifecycle event")
	}
	if math.IsNaN(in.PositionQty) || math.IsInf(in.PositionQty, 0) || in.PositionQty < 0 {
		return ConstitutionLifecycleResult{}, errors.New("invalid position quantity")
	}
	switch in.CapitalAuthority {
	case "", CapitalAuthorityDenied, CapitalAuthorityUnknown, CapitalAuthorityGranted:
	default:
		return ConstitutionLifecycleResult{}, errors.New("unknown capital authority")
	}
	fail := func() (ConstitutionLifecycleResult, error) {
		return ConstitutionLifecycleResult{}, errors.New("transition not allowed: " + string(in.State) + " / " + string(in.Event))
	}
	// Safety overrides have absolute priority.
	switch in.Event {
	case LifecycleHalt, LifecycleRiskVeto:
		return ConstitutionLifecycleResult{State: LifecycleHalted, Action: LifecycleActionHalt, Reason: "risk veto/halt override"}, nil
	case LifecycleEmergencyRisk:
		if in.State == LifecycleHalted {
			return ConstitutionLifecycleResult{State: LifecycleHalted, Action: LifecycleActionHalt, Reason: "already halted"}, nil
		}
		return ConstitutionLifecycleResult{State: LifecycleEmergencyDeRisk, Action: LifecycleActionSubmitEmergency, Reason: "emergency de-risk override"}, nil
	case LifecycleSuspend:
		if in.State == LifecycleHalted {
			return ConstitutionLifecycleResult{State: LifecycleHalted, Action: LifecycleActionHalt, Reason: "already halted"}, nil
		}
		return ConstitutionLifecycleResult{State: LifecycleSuspended, Action: LifecycleActionSuspend, Reason: "new risk suspended"}, nil
	}
	if in.State == LifecycleHalted {
		return fail()
	}

	switch in.State {
	case LifecycleWait, LifecycleFlat:
		switch in.Event {
		case LifecycleEntryRequested:
			if !in.NewRiskAllowed || in.CapitalAuthority != CapitalAuthorityGranted {
				return ConstitutionLifecycleResult{State: in.State, Action: LifecycleActionObserve, Reason: "capital authority not granted or new risk not allowed"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleEntryPending, Action: LifecycleActionSubmitEntry, Reason: "entry admitted", NewRiskAllowed: true}, nil
		case LifecycleRecoveryStarted:
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "recovery observation started"}, nil
		case LifecycleExitRequested:
			if in.PositionQty > 0 {
				return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested while position open"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionNoop, Reason: "already flat"}, nil
		default:
			return fail()
		}
	case LifecycleRecoveryObservation:
		switch in.Event {
		case LifecycleEntryRequested:
			// Recovery observation is a hard risk boundary, not a strategy
			// judgment. Even a granted capital authority cannot bypass it.
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "recovery observation blocks new entry"}, nil
		case LifecycleRecoveryComplete:
			return ConstitutionLifecycleResult{State: LifecycleWait, Action: LifecycleActionObserve, Reason: "recovery complete"}, nil
		case LifecycleExitRequested:
			if in.PositionQty > 0 {
				return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested while position open"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionNoop, Reason: "already flat"}, nil
		default:
			return fail()
		}
	case LifecycleEntryPending:
		switch in.Event {
		case LifecycleOrderSubmitted:
			return ConstitutionLifecycleResult{State: LifecycleEntryPending, Action: LifecycleActionWaitFill, Reason: "entry order pending"}, nil
		case LifecycleOrderPartial:
			return ConstitutionLifecycleResult{State: LifecycleProbeOpen, Action: LifecycleActionWaitFill, Reason: "partial entry; probe open"}, nil
		case LifecycleOrderFilled:
			if in.PositionQty <= 0 {
				return fail()
			}
			return ConstitutionLifecycleResult{State: LifecycleProbeOpen, Action: LifecycleActionObserve, Reason: "entry filled; probe open"}, nil
		case LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleReconciling, Action: LifecycleActionReconcileOnly, Reason: "entry order outcome unknown"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested"}, nil
		default:
			return fail()
		}
	case LifecycleProbeOpen:
		switch in.Event {
		case LifecycleConfirmRequested:
			return ConstitutionLifecycleResult{State: LifecycleConfirmationPending, Action: LifecycleActionSubmitConfirm, Reason: "confirmation requested"}, nil
		case LifecycleOrderPartial, LifecycleOrderFilled:
			return ConstitutionLifecycleResult{State: LifecycleProbeOpen, Action: LifecycleActionWaitFill, Reason: "probe order update"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested"}, nil
		case LifecycleProfitTrigger:
			return ConstitutionLifecycleResult{State: LifecycleProfitManage, Action: LifecycleActionManageProfit, Reason: "profit management triggered"}, nil
		default:
			return fail()
		}
	case LifecycleConfirmationPending:
		switch in.Event {
		case LifecycleOrderSubmitted, LifecycleOrderPartial:
			return ConstitutionLifecycleResult{State: LifecycleConfirmationPending, Action: LifecycleActionWaitFill, Reason: "confirmation order pending"}, nil
		case LifecycleOrderFilled:
			return ConstitutionLifecycleResult{State: LifecycleConfirmedOpen, Action: LifecycleActionObserve, Reason: "confirmed position open"}, nil
		case LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleReconciling, Action: LifecycleActionReconcileOnly, Reason: "confirmation order outcome unknown"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested"}, nil
		default:
			return fail()
		}
	case LifecycleConfirmedOpen, LifecycleHold:
		switch in.Event {
		case LifecycleProfitTrigger:
			return ConstitutionLifecycleResult{State: LifecycleProfitManage, Action: LifecycleActionManageProfit, Reason: "profit management triggered"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested"}, nil
		default:
			return fail()
		}
	case LifecycleProfitManage:
		switch in.Event {
		case LifecycleProfitTrigger:
			return ConstitutionLifecycleResult{State: LifecycleProfitManage, Action: LifecycleActionManageProfit, Reason: "profit management continues"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "profit exit requested"}, nil
		default:
			return fail()
		}
	case LifecycleExitPending:
		switch in.Event {
		case LifecycleOrderSubmitted:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionWaitFill, Reason: "exit order pending"}, nil
		case LifecycleOrderPartial:
			return ConstitutionLifecycleResult{State: LifecycleExitPartial, Action: LifecycleActionWaitFill, Reason: "partial exit"}, nil
		case LifecycleOrderFilled:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "exit filled; flat"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleExitPartial, Action: LifecycleActionWaitFill, Reason: "partial residual position"}, nil
		case LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleExitConfirmation, Action: LifecycleActionReconcileOnly, Reason: "exit outcome unknown"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit outstanding"}, nil
		default:
			return fail()
		}
	case LifecycleExitPartial:
		switch in.Event {
		case LifecycleOrderPartial, LifecycleOrderSubmitted:
			return ConstitutionLifecycleResult{State: LifecycleExitPartial, Action: LifecycleActionWaitFill, Reason: "partial exit pending"}, nil
		case LifecycleOrderFilled:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "residual exit filled"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleExitPartial, Action: LifecycleActionWaitFill, Reason: "residual position remains"}, nil
		case LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleExitConfirmation, Action: LifecycleActionReconcileOnly, Reason: "exit outcome unknown"}, nil
		case LifecycleExitRequested:
			return ConstitutionLifecycleResult{State: LifecycleExitPartial, Action: LifecycleActionSubmitExit, Reason: "exit remaining position"}, nil
		default:
			return fail()
		}
	case LifecycleExitConfirmation:
		switch in.Event {
		case LifecycleReconcileStarted, LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleExitConfirmation, Action: LifecycleActionReconcileOnly, Reason: "exit reconciliation pending"}, nil
		case LifecycleReconcileCompleted:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "exit reconciled flat"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "residual position under observation"}, nil
		default:
			return fail()
		}
	case LifecycleReconciling:
		switch in.Event {
		case LifecycleReconcileStarted, LifecycleOrderUnknown:
			return ConstitutionLifecycleResult{State: LifecycleReconciling, Action: LifecycleActionReconcileOnly, Reason: "reconciliation pending"}, nil
		case LifecycleReconcileCompleted:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "reconciled flat"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "reconciled position under observation"}, nil
		default:
			return fail()
		}
	case LifecycleSuspended:
		switch in.Event {
		case LifecycleRecoveryStarted:
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "recovery observation started"}, nil
		case LifecycleExitRequested:
			if in.PositionQty > 0 {
				return ConstitutionLifecycleResult{State: LifecycleExitPending, Action: LifecycleActionSubmitExit, Reason: "exit requested while suspended"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionNoop, Reason: "already flat"}, nil
		default:
			return fail()
		}
	case LifecycleEmergencyDeRisk:
		switch in.Event {
		case LifecycleOrderSubmitted, LifecycleOrderPartial:
			return ConstitutionLifecycleResult{State: LifecycleEmergencyDeRisk, Action: LifecycleActionSubmitEmergency, Reason: "emergency reduction pending"}, nil
		case LifecycleOrderFilled:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "emergency reduction complete"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleEmergencyDeRisk, Action: LifecycleActionSubmitEmergency, Reason: "emergency reduction residual"}, nil
		case LifecycleOrderUnknown, LifecycleReconcileStarted:
			return ConstitutionLifecycleResult{State: LifecycleReconciling, Action: LifecycleActionReconcileOnly, Reason: "emergency order outcome unknown"}, nil
		case LifecycleReconcileCompleted:
			if in.PositionQty <= 0 {
				return ConstitutionLifecycleResult{State: LifecycleFlat, Action: LifecycleActionObserve, Reason: "emergency reconciled flat"}, nil
			}
			return ConstitutionLifecycleResult{State: LifecycleRecoveryObservation, Action: LifecycleActionObserve, Reason: "emergency residual under observation"}, nil
		default:
			return fail()
		}
	}
	return fail()
}
