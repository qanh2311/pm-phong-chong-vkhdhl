package repositories

import "errors"

var (
	ErrDualUseGroupNotFound       = errors.New("dual-use group not found")
	ErrDualUseGroupInactive       = errors.New("dual-use group is inactive")
	ErrDualUseGroupHasActiveGoods = errors.New("dual-use group has active goods")
	ErrDualUseGroupHasGoods       = errors.New("dual-use group has goods")
	ErrDualUseGoodHasWMDTypes     = errors.New("dual-use good has WMD type links")
	ErrWMDGroupNotFound           = errors.New("WMD group not found")
	ErrWMDGroupInactive           = errors.New("WMD group is inactive")
	ErrWMDGroupHasActiveTypes     = errors.New("WMD group has active types")
	ErrWMDGroupHasTypes           = errors.New("WMD group has types")
	ErrWMDTypeHasReferences       = errors.New("WMD type has references")
)
