package gitea

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataSourceGiteaRepos_basic(t *testing.T) {
	// Randomize fixture names so concurrent runs and retries after a failed
	// cleanup don't collide on the Gitea instance. Gitea lowercases
	// usernames, so the comparison target uses the lowercased form.
	suffix := acctest.RandString(8)
	username := strings.ToLower("repos_ds_test_user_" + suffix)
	repoName := "repos-ds-test-" + suffix
	wantFullName := username + "/" + repoName

	resource.Test(t, resource.TestCase{
		PreCheck:  func() { testAccPreCheck(t) },
		Providers: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccDataSourceGiteaReposConfig(username, repoName),
				Check: resource.ComposeTestCheckFunc(
					testAccDataSourceGiteaReposContains(
						"data.gitea_repos.by_owner",
						wantFullName,
					),
					resource.TestCheckResourceAttrSet("data.gitea_repos.by_owner", "id"),
					resource.TestCheckResourceAttrSet("data.gitea_repos.by_owner", "full_names.#"),
				),
			},
		},
	})
}

// testAccDataSourceGiteaReposContains asserts that one of the entries in the
// data source's "repos" list has the expected full_name. It walks the
// flattened TypeList attributes (repos.<i>.full_name) directly so we don't
// need to know the order or count up front.
func testAccDataSourceGiteaReposContains(src, wantFullName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ds, ok := s.RootModule().Resources[src]
		if !ok {
			return fmt.Errorf("data source %s not found in state", src)
		}
		attrs := ds.Primary.Attributes

		countStr, ok := attrs["repos.#"]
		if !ok {
			return fmt.Errorf("data source %s has no repos attribute", src)
		}
		count, err := strconv.Atoi(countStr)
		if err != nil {
			return fmt.Errorf("repos.# is not an int: %s", countStr)
		}
		if count == 0 {
			return fmt.Errorf("data source %s returned zero repos; expected to find %q", src, wantFullName)
		}

		for i := 0; i < count; i++ {
			if attrs[fmt.Sprintf("repos.%d.full_name", i)] == wantFullName {
				return nil
			}
		}
		return fmt.Errorf("data source %s does not contain repo %q (got %d repos)", src, wantFullName, count)
	}
}

func testAccDataSourceGiteaReposConfig(username, repoName string) string {
	return fmt.Sprintf(`
resource "gitea_user" "owner" {
  username   = "%[1]s"
  login_name = "%[1]s"
  password   = "Geheim1!"
  email      = "%[1]s@user.dev"
}

resource "gitea_repository" "fixture" {
  username     = gitea_user.owner.username
  name         = "%[2]s"
  private      = true
  issue_labels = "Default"
  license      = "MIT"
  gitignores   = "Go"
}

data "gitea_repos" "by_owner" {
  owner = gitea_user.owner.username

  depends_on = [gitea_repository.fixture]
}
`, username, repoName)
}
