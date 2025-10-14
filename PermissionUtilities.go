package permissionutilities

import (
	"fmt"
	"strings"
)

// For a formatted comprehensive permission representation.
const permissionBuildFormat_ string = "%s::%s::%s::%s"
const permissionBuildFormatDelim_ string = "::"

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
	// user defined base/scope for which a permission entry applies
	Base string
	// user action defined by the permission.
	Action string
	// kind/category of resource being referred to.
	ResourceType string
	// exact resource a permission is tied to.
	ResourceId string
}

type ValidationError struct {
	error string
}

func (instance *ValidationError) Error() string {
	return instance.error
}

func isValidElement_(element_ string) bool {
	for _, c := range element_ {
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' ||
			c == '_' || c == '*' || c == '-') {
			return false
		}
	}

	return len(element_) > 0
}

// Creates the string representation of the permission
func (instance *Permission) Build() string {
	return fmt.Sprintf(
		permissionBuildFormat_,
		instance.Base,
		instance.Action,
		instance.ResourceType,
		instance.ResourceId,
	)
}

func (instance *Permission) Validate() error {
	if !isValidElement_(instance.Base) {
		return &ValidationError{error: "Invalid 'Base' element."}
	}

	if !isValidElement_(instance.Action) {
		return &ValidationError{error: "Invalid 'Action' element."}
	}

	if !isValidElement_(instance.ResourceType) {
		return &ValidationError{error: "Invalid 'ResourceType' element."}
	}

	if !isValidElement_(instance.ResourceId) {
		return &ValidationError{error: "Invalid 'ResourceId' element."}
	}

	return nil
}

// Parses a permission string to create a permission instance
func Parse(permission string) (*Permission, error) {
	entries := strings.SplitN(permission, permissionBuildFormatDelim_, 4)

	instance := Permission{
		Base:         entries[0],
		Action:       entries[1],
		ResourceType: entries[2],
		ResourceId:   entries[3],
	}

	err := instance.Validate()
	if err != nil {
		return nil, err
	}

	return &instance, nil
}

// Creates a permission instance from specified aspects
func Create(base, action, resourceType, resourceId string) *Permission {
	instance := Permission{
		Base:         base,
		Action:       action,
		ResourceType: resourceType,
		ResourceId:   resourceId,
	}

	err := instance.Validate()
	if err != nil {
		return nil
	}

	return &instance
}

// Compares permission values for similarity, or override
func check_(required, value string, override *string) bool {
	required_ := strings.Compare(required, value) == 0

	if !required_ && override != nil {
		required_ = strings.Compare(*override, value) == 0
	}

	return required_
}

// Checks two permissions for similarity
func checkPermission_(required *Permission, permission *Permission) bool {
	baseAll_ := BASE_ALL
	baseCheck := check_(required.Base, permission.Base, &baseAll_)

	actionAll_ := ACTION_ALL
	actionCheck := check_(required.Action, permission.Action, &actionAll_)

	rTypeAll_ := RESOURCE_TYPE_ALL
	rTypeCheck := check_(required.ResourceType, permission.ResourceType, &rTypeAll_)

	rIdAll_ := RESOURCE_ID_ALL
	rIdCheck := check_(required.ResourceId, permission.ResourceId, &rIdAll_)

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
