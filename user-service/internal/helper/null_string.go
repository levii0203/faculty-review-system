package helper


func NullString(s *string) interface{} {
	if *s == "" || s==nil {
		return nil
	}
	return s
}