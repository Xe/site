function "annual" {
  params = [rate]
  result = { amount = rate, currency = "USD", per = "year" }
}

function "hourly" {
  params = [rate]
  result = merge(annual(rate), { per = "hour" })
}

function "annual_cad" {
  params = [rate]
  result = merge(annual(rate), { currency = "CAD" })
}
