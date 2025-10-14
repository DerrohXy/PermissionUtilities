package permissionutilities

import (
	"fmt"
	"strings"
	"testing"
)

func TestCase1(t *testing.T) {
	base_ := "some-base"
	action_ := "some-action"
	resourceType_ := "some-resource-type"
	resourceId_ := "some-resource-id"

	instance_ := Create(
		base_, action_, resourceType_, resourceId_,
	)
	instance_rep_ := instance_.Build()
	raw_ := fmt.Sprintf(permissionBuildFormat_, base_, action_, resourceType_, resourceId_)

	if !(strings.Compare(
		instance_rep_,
		raw_,
	) == 0) {
		t.Fatalf("Representation mismatch : %s -> %s\n", instance_rep_, raw_)
	}

	parsed_instance_, err_ := Parse(instance_rep_)
	if err_ != nil {
		t.Log(err_)
		t.Fatal("Error parsing permission.")
	}

	if !checkPermission_(instance_, parsed_instance_) {
		t.Fatal("Parsed permission mismatch.")
	}

	parsed_raw_instance_, err_ := Parse(raw_)
	if err_ != nil {
		t.Log(err_)
		t.Fatal("Error parsing permission.")
	}

	if !checkPermission_(parsed_instance_, parsed_raw_instance_) {
		t.Fatal("Parsed permission mismatch.")
	}
}

func TestCase2(t *testing.T) {
	//
}
