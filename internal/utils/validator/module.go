package validator

import (
	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validator *validator.Validate
}

func NewValidator() *Validator {
	validate := &Validator{validator: validator.New()}
	// validate.RegisterCustomTypeFunc()

	return validate
}

//func (v *Validator) RegisterCustomTypeFunc() {
//	v.validator.RegisterStructValidation(ValidateValuer, pgtype.UUID{})
//}
//
//func ValidateValuer(sl validator.StructLevel) {
//	if valuer, ok := field.Interface().(driver.Valuer); ok {
//
//		val, err := valuer.Value()
//		if err == nil {
//			return val
//		}
//		// handle the error how you want
//	}
//
//	return nil
//}
