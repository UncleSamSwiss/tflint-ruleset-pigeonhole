data "http" "misplaced" {
  url = "https://example.com"
}

resource "null_resource" "misplaced" {}

output "misplaced" {
  value = 1
}
