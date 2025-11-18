// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccLifecycleDebugResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccLifecycleDebugResourceConfig("one"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("id"),
						knownvalue.StringExact("lifecycle-debug-id"),
					),
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("defaulted"),
						knownvalue.StringExact("lifecycle-debug value when not configured"),
					),
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("configurable_attribute"),
						knownvalue.StringExact("one"),
					),
				},
			},
			// ImportState testing
			{
				ResourceName:      "lifecycle-debug.test",
				ImportState:       true,
				ImportStateVerify: true,
				// This is not normally necessary, but is here because this
				// lifecycle-debug code does not have an actual upstream service.
				// Once the Read method is able to refresh information from
				// the upstream service, this can be removed.
				ImportStateVerifyIgnore: []string{"configurable_attribute", "defaulted"},
			},
			// Update and Read testing
			{
				Config: testAccLifecycleDebugResourceConfig("two"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("id"),
						knownvalue.StringExact("lifecycle-debug-id"),
					),
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("defaulted"),
						knownvalue.StringExact("lifecycle-debug value when not configured"),
					),
					statecheck.ExpectKnownValue(
						"lifecycle-debug.test",
						tfjsonpath.New("configurable_attribute"),
						knownvalue.StringExact("two"),
					),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccLifecycleDebugResourceConfig(configurableAttribute string) string {
	return fmt.Sprintf(`
resource "lifecycle-debug" "test" {
  configurable_attribute = %[1]q
}
`, configurableAttribute)
}
