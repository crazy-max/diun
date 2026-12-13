variable "GO_VERSION" {
  default = null
}

target "_common" {
  args = {
    GO_VERSION = GO_VERSION
  }
}

group "default" {
  targets = ["test"]
}

group "validate" {
  targets = ["lint", "gopls-analyze"]
}

target "lint" {
  inherits = ["_common"]
  target = "lint"
  output = ["type=cacheonly"]
}

target "gopls-analyze" {
  inherits = ["lint"]
  target = "gopls-analyze"
}

target "test" {
  inherits = ["_common"]
  target = "test-coverage"
  output = ["."]
}
