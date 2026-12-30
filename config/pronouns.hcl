locals {
  xe = {
    accusative            = "xer"
    nominative            = "xe"
    possessive            = "xers"
    possessive_determiner = "xer"
    reflexive             = "xerself"
    singular              = true
  }
  they = {
    accusative            = "them"
    nominative            = "they"
    possessive            = "theirs"
    possessive_determiner = "their"
    reflexive             = "themselves"
    singular              = false
  }
  she = {
    accusative            = "her"
    nominative            = "she"
    possessive            = "hers"
    possessive_determiner = "her"
    reflexive             = "herself"
    singular              = true
  }
}

pronouns = [local.xe, local.they, local.she]
