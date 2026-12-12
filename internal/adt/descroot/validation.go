package descroot

// ValidateRef checks that a caller's namespace and expected revision identify this root.
func (rec RootRec) ValidateRef(ref RootRef) error {
	if !rec.DescNS.Equal(ref.DescNS) || rec.RootPtr.DescRN != ref.DescRN {
		return ErrConcurrentModification
	}
	return nil
}
