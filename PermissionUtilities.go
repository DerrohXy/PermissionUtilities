package permissionutilities

import (
	"fmt"
	"strings"
)

const permissionFormat_ string = "%s::%s::%s::%s"

const BASE_ALL string = "*"
const ACTION_ALL = "*"
const RESOURCE_TYPE_ALL = "*"
const RESOURCE_ID_ALL = "*"

type Permission struct {
	Base         string
	Action       string
	ResourceType string
	ResourceID   string
}

func (instance *Permission) Build() string {
	return fmt.Sprintf(permissionFormat_, instance.Base, instance.Action, instance.ResourceType, instance.ResourceID)
}

func Parse(permission *string) (*Permission, error) {
	var instance Permission

	_, err := fmt.Sscanf(*permission, permissionFormat_, &instance.Base, &instance.Action, &instance.ResourceType, &instance.ResourceID)
	if err != nil {
		return nil, err
	}

	return &instance, nil
}

func Create(base, action, resourceType, resourceId *string) *Permission {
	instance := Permission{
		Base:         *base,
		Action:       *action,
		ResourceType: *resourceType,
		ResourceID:   *resourceId,
	}

	return &instance
}

func check_(required, value, override *string) bool {
	if required == nil || value == nil {
		return false
	}

	required_ := strings.Compare(*required, *value) == 0

	if !required_ && override != nil {
		required_ = strings.Compare(*override, *value) == 0
	}

	return required_
}

func checkPermission_(required *Permission, permission *Permission) bool {
	baseAll_ := BASE_ALL
	baseCheck := check_(&required.Base, &permission.Base, &baseAll_)

	actionAll_ := ACTION_ALL
	actionCheck := check_(&required.Action, &permission.Action, &actionAll_)

	rTypeAll_ := RESOURCE_TYPE_ALL
	rTypeCheck := check_(&required.ResourceType, &permission.ResourceType, &rTypeAll_)

	rIdAll_ := RESOURCE_ID_ALL
	rIdCheck := check_(&required.ResourceID, &permission.ResourceID, &rIdAll_)

	return baseCheck && actionCheck && rTypeCheck && rIdCheck
}

func CheckPermission(required *Permission, permissions ...*Permission) bool {
	for _, t := range permissions {
		if checkPermission_(required, t) {
			return true
		}
	}

	return false
}

func CheckPermissions(required *[]Permission, permissions ...*Permission) bool {
	for _, t := range *required {
		if !CheckPermission(&t, permissions...) {
			return false
		}
	}

	return true
}
