locals {
  xeserv = {
    defunct  = false
    location = local.ottawa
    name     = "Xeserv"
    tagline  = "Uber for developer marketing consulting"
    url      = "https://xeserv.us"
  }
  fly_io = {
    defunct  = false
    location = local.chicago
    name     = "Fly.io"
    tagline  = "A platform to run code close to users. Deploy the same app to 35 datacentres worldwide in seconds."
    url      = "https://fly.io"
  }
  tailscale = {
    defunct  = false
    location = local.toronto
    name     = "Tailscale"
    tagline  = "a zero config VPN for building secure networks. Install on any device in minutes. Remote access from any network or physical location."
    url      = "https://tailscale.com"
  }
  lightspeed_pos = {
    defunct  = false
    location = local.montreal_alt
    name     = "Lightspeed POS"
    tagline  = "a provider of retail, ecommerce and point-of-sale solutions for small and medium scale businesses."
    url      = "https://lightspeedhq.com"
  }
  heroku = {
    defunct  = false
    location = local.san_fransisco
    name     = "Heroku"
    tagline  = "a cloud Platform-as-a-Service (PaaS) that created the term 'platform as a service'. Heroku currently supports several programming languages that are commonly used on the web. Heroku, one of the first cloud platforms, has been in development since June 2007, when it supported only the Ruby programming language, but now supports Java, Node.js, Scala, Clojure, Python, PHP, and Go."
    url      = "https://heroku.com"
  }
  mbo_partners_heroku = {
    defunct  = false
    location = local.herndon
    name     = "MBO Partners (Heroku)"
    tagline  = "a staffing agency used to contract me for Heroku."
  }
  backplane_io = {
    defunct  = true
    location = local.san_fransisco
    name     = "Backplane.io"
    tagline  = ""
  }
  pure_storage = {
    defunct  = false
    location = local.mountain_view
    name     = "Pure Storage"
    tagline  = "a Mountain View, California-based enterprise data flash storage company founded in 2009. It is traded on the NYSE (PSTG)."
    url      = "https://www.purestorage.com/"
  }
  imvu = {
    defunct  = false
    location = local.redwood_city
    name     = "IMVU"
    tagline  = "a company whose mission is to help people find and communicate with eachother. Their main product is a 3D avatar-based chat client and its surrounding infrastructure allowing creators to make content for the avatars to wear."
    url      = "https://imvu.com"
  }
  vtcsecure = {
    defunct  = false
    location = local.clearwater
    name     = "VTCSecure"
    tagline  = "a company dedicated to helping with custom and standard audio/video conferencing solutions. They specialize in helping the deaf and blind communicate over today's infrastructure without any trouble on their end."
    url      = "https://www.vtcsecure.com/"
  }
  appen = {
    defunct  = false
    location = local.san_francisco
    name     = "Appen"
    tagline  = "is a company that uses crowdsourcing to have its customers submit tasks to be done, similar to Amazon's Mechanical Turk."
    url      = "https://appen.com/"
  }
  opdemand = {
    defunct  = true
    location = local.boulder
    name     = "OpDemand"
    tagline  = "the company behind the open source project Deis, a distributed platform-as-a-service (PaaS) designed from the ground up to emulate Heroku but on privately owned servers."
  }
  symplicity = {
    defunct  = false
    location = local.arlington
    name     = "Symplicity"
    tagline  = "a company that provides students with the tools and connections they need to enhance their employability while preparing to succeed in today's job market."
    url      = "https://www.symplicity.com"
  }
}
