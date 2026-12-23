module "app" {
  source = "./modules/app"
}

resource "time_sleep" "misplaced" {}
