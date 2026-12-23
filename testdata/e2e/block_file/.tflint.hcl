plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
}

rule "pigeonhole_block_file" {
  enabled  = true
  severity = "warning"
  files = {
    module   = ["modules.tf"]
    provider = ["providers*.tf"]
    output   = ["outputs.tf"]
  }
}
