package cast

import (
	"errors"
)

func castBooleanOption(value string)(bool,error){
	if value=="true"{return true,nil};if value=="false"{return false,nil}
	return false,errors.New("invalid boolean")
}
