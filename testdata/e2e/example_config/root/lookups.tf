# Data sources aren't checked: the example sets blocks = ["resource"], and
# pigeonhole_block_file has no files entry for data.
data "http" "ip" {
  url = "https://example.com"
}
