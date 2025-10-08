package permissionutilities

import (
	"fmt"
	"strings"
)

// For a formatted comprehensive permission representation.
const permissionFormat_ string = "%s::%s::%s::%s"

// Implies "all" in the "Base" field
const BASE_ALL string = "*"

// Implies "all" in the "Action" field
const ACTION_ALL = "*"

// Implies "all" in the "ResourceType" field
const RESOURCE_TYPE_ALL = "*"

// Implies "all" in the "ResourceId" field
const RESOURCE_ID_ALL = "*"

// Composite wrapper for a permission entry
type Permission struct {
	Base         string
	Action       string
	ResourceType string
	ResourceId   string
}

// Creates the string representation of the permission
func (instance *Permission) Build() string {
	return fmt.Sprintf(
		permissionFormat_,
		instance.Base,
		instance.Action,
		instance.ResourceType,
		instance.ResourceId,
	)
}

// Parses a permission string to create a permission instance
func Parse(permission *string) (*Permission, error) {
	var instance Permission

	_, err := fmt.Sscanf(
		*permission,
		permissionFormat_,
		&instance.Base,
		&instance.Action,
		&instance.ResourceType,
		&instance.ResourceId,
	)
	if err != nil {
		return nil, err
	}

	return &instance, nil
}

// Creates a permission instance from specified aspects
func Create(base, action, resourceType, resourceId *string) *Permission {
	instance := Permission{
		Base:         *base,
		Action:       *action,
		ResourceType: *resourceType,
		ResourceId:   *resourceId,
	}

	return &instance
}

// Compares permission values for similarity, or override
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

// Checks two permissions for similarity
func checkPermission_(required *Permission, permission *Permission) bool {
	baseAll_ := BASE_ALL
	baseCheck := check_(&required.Base, &permission.Base, &baseAll_)

	actionAll_ := ACTION_ALL
	actionCheck := check_(&required.Action, &permission.Action, &actionAll_)

	rTypeAll_ := RESOURCE_TYPE_ALL
	rTypeCheck := check_(&required.ResourceType, &permission.ResourceType, &rTypeAll_)

	rIdAll_ := RESOURCE_ID_ALL
	rIdCheck := check_(&required.ResourceId, &permission.ResourceId, &rIdAll_)

	return baseCheck && actionCheck && rTypeCheck && rIdCheck
}

// Checks a required permission against a list of provided permissions
// Checks whether the required permission is among the listed
func CheckPermission(required *Permission, permissions ...*Permission) bool {
	for _, t := range permissions {
		if checkPermission_(required, t) {
			return true
		}
	}

	return false
}

// Similarly for CheckPermission, but checks against multiple required permissions
func CheckPermissions(required *[]Permission, permissions ...*Permission) bool {
	for _, t := range *required {
		if !CheckPermission(&t, permissions...) {
			return false
		}
	}

	return true
}
