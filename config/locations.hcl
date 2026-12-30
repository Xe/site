locals {
  ottawa = {
    city              = "Ottawa"
    country           = "CAN"
    remote            = true
    state_or_province = "ON"
  }
  chicago = {
    city              = "Chicago"
    country           = "USA"
    remote            = true
    state_or_province = "IL"
  }
  toronto = merge(local.ottawa, { city = "Toronto" })
  montreal = {
    city              = "Montreal"
    country           = "CAN"
    remote            = true
    state_or_province = "QC"
  }
  montreal_alt  = merge(local.montreal, { remote = false })
  san_fransisco = merge(local.mountain_view, { city = "San Fransisco" })
  mountain_view = {
    city              = "Mountain View"
    country           = "USA"
    remote            = false
    state_or_province = "CA"
  }
  bellevue = merge(local.mercer_island, { city = "Bellevue" })
  herndon = {
    city              = "Herndon"
    country           = "USA"
    remote            = true
    state_or_province = "VA"
  }
  redwood_city = merge(local.mountain_view, { city = "Redwood City" })
  clearwater = {
    city              = "Clearwater"
    country           = "USA"
    remote            = true
    state_or_province = "FL"
  }
  mercer_island = {
    city              = "Mercer Island"
    country           = "USA"
    remote            = true
    state_or_province = "WA"
  }
  san_francisco = merge(local.mountain_view, { city = "San Francisco", remote = true })
  boulder = {
    city              = "Boulder"
    country           = "USA"
    remote            = true
    state_or_province = "CO"
  }
  arlington = {
    city              = "Arlington"
    country           = "USA"
    remote            = false
    state_or_province = "VA"
  }
}
