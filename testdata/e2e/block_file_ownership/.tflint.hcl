plugin "terraform" {
  enabled = false
}

plugin "pigeonhole" {
  enabled = true
}

rule "pigeonhole_block_file" {
  enabled = true
  files = {
    resource = ["resources.tf"]
    data     = ["data.tf"]
    output   = ["outputs.tf"]
  }
}

rule "pigeonhole_resource_file" {
  enabled = true
  blocks  = ["data"]
}
