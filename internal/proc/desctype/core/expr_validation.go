package core

import (
	"fmt"
)

func CheckSpec(got, want ExprSpec) error {
	switch wantSpec := want.(type) {
	case OneSpec:
		_, ok := got.(OneSpec)
		if !ok {
			return ErrSpecTypeMismatch(got, want)
		}
		return nil
	case TensorSpec:
		gotSpec, ok := got.(TensorSpec)
		if !ok {
			return ErrSpecTypeMismatch(got, want)
		}
		err := CheckSpec(gotSpec.Val, wantSpec.Val)
		if err != nil {
			return err
		}
		return CheckSpec(gotSpec.Cont, wantSpec.Cont)
	case LolliSpec:
		gotSpec, ok := got.(LolliSpec)
		if !ok {
			return ErrSpecTypeMismatch(got, want)
		}
		err := CheckSpec(gotSpec.Val, wantSpec.Val)
		if err != nil {
			return err
		}
		return CheckSpec(gotSpec.Cont, wantSpec.Cont)
	case PlusSpec:
		gotSpec, ok := got.(PlusSpec)
		if !ok {
			return ErrSpecTypeMismatch(got, want)
		}
		if len(gotSpec.Choices) != len(wantSpec.Choices) {
			return fmt.Errorf("choices mismatch: want %v items, got %v items", len(wantSpec.Choices), len(gotSpec.Choices))
		}
		for wantLab, wantCont := range wantSpec.Choices {
			gotCont, ok := gotSpec.Choices[wantLab]
			if !ok {
				return fmt.Errorf("label mismatch: want %v, got nothing", wantLab)
			}
			err := CheckSpec(gotCont, wantCont)
			if err != nil {
				return err
			}
		}
		return nil
	case WithSpec:
		gotSpec, ok := got.(WithSpec)
		if !ok {
			return ErrSpecTypeMismatch(got, want)
		}
		if len(gotSpec.Choices) != len(wantSpec.Choices) {
			return fmt.Errorf("choices mismatch: want %v items, got %v items", len(wantSpec.Choices), len(gotSpec.Choices))
		}
		for wantLab, wantCont := range wantSpec.Choices {
			gotCont, ok := gotSpec.Choices[wantLab]
			if !ok {
				return fmt.Errorf("label mismatch: want %v, got nothing", wantLab)
			}
			err := CheckSpec(gotCont, wantCont)
			if err != nil {
				return err
			}
		}
		return nil
	default:
		panic(ErrUnexpectedExprSpecType(want))
	}
}

// aka eqtp
func CheckRec(got, want ExprRec) error {
	switch wantRec := want.(type) {
	case OneRec:
		_, ok := got.(OneRec)
		if !ok {
			return ErrSnapTypeMismatch(got, want)
		}
		return nil
	case TensorRec:
		gotRec, ok := got.(TensorRec)
		if !ok {
			return ErrSnapTypeMismatch(got, want)
		}
		err := CheckRec(gotRec.Val, wantRec.Val)
		if err != nil {
			return err
		}
		return CheckRec(gotRec.Cont, wantRec.Cont)
	case LolliRec:
		gotRec, ok := got.(LolliRec)
		if !ok {
			return ErrSnapTypeMismatch(got, want)
		}
		err := CheckRec(gotRec.Val, wantRec.Val)
		if err != nil {
			return err
		}
		return CheckRec(gotRec.Cont, wantRec.Cont)
	case PlusRec:
		gotRec, ok := got.(PlusRec)
		if !ok {
			return ErrSnapTypeMismatch(got, want)
		}
		if len(gotRec.Choices) != len(wantRec.Choices) {
			return fmt.Errorf("choices mismatch: want %v items, got %v items", len(wantRec.Choices), len(gotRec.Choices))
		}
		for wantLab, wantCont := range wantRec.Choices {
			gotCont, ok := gotRec.Choices[wantLab]
			if !ok {
				return fmt.Errorf("label mismatch: want %v, got nothing", wantLab)
			}
			err := CheckRec(gotCont, wantCont)
			if err != nil {
				return err
			}
		}
		return nil
	case WithRec:
		gotRec, ok := got.(WithRec)
		if !ok {
			return ErrSnapTypeMismatch(got, want)
		}
		if len(gotRec.Choices) != len(wantRec.Choices) {
			return fmt.Errorf("choices mismatch: want %v items, got %v items", len(wantRec.Choices), len(gotRec.Choices))
		}
		for wantLab, wantChoice := range wantRec.Choices {
			gotChoice, ok := gotRec.Choices[wantLab]
			if !ok {
				return fmt.Errorf("label mismatch: want %v, got nothing", wantLab)
			}
			err := CheckRec(gotChoice, wantChoice)
			if err != nil {
				return err
			}
		}
		return nil
	default:
		panic(ErrUnexpectedExprRecType(want))
	}
}

func ErrUnexpectedExprSpecType(got ExprSpec) error {
	return fmt.Errorf("spec type unexpected: %T", got)
}

func ErrUnexpectedExprRefType(got ExprRef) error {
	return fmt.Errorf("ref type unexpected: %T", got)
}

func ErrUnexpectedExprRecType(got ExprRec) error {
	return fmt.Errorf("rec type unexpected: %T", got)
}

func ErrSpecTypeMismatch(got, want ExprSpec) error {
	return fmt.Errorf("spec type mismatch: want %T, got %T", want, got)
}

func ErrSnapTypeMismatch(got, want ExprRec) error {
	return fmt.Errorf("root type mismatch: want %T, got %T", want, got)
}
