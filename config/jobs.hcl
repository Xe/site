job "Xeserv" {
  company          = local.xeserv
  contract         = false
  hide_from_resume = false
  highlights       = ["Developer relations", "Content creation", "Technical writing", "Video production", "Generative AI consulting"]
  locations        = [local.ottawa]
  salary           = annual_cad(150000)
  start_date       = "2024-08-30"
  title            = "Chief Executive Officer"
}

job "Fly.io" {
  company          = local.fly_io
  contract         = false
  end_date         = "2024-08-30"
  hide_from_resume = false
  highlights       = ["Developer marketing", "Developer relations", "Technical writing", "Team building"]
  leave_reason     = "mass layoffs"
  locations        = [local.ottawa]
  salary           = annual_cad(260000)
  start_date       = "2024-01-07"
  title            = "Senior Technophilosopher"
}

job "Fly.io" {
  company          = local.fly_io
  contract         = true
  end_date         = "2024-01-06"
  hide_from_resume = false
  highlights       = ["Developer marketing"]
  leave_reason     = "got hired full-time"
  locations        = [local.ottawa]
  salary = {
    amount   = 15000
    currency = "USD"
    per      = "month"
  }
  start_date = "2023-11-06"
  title      = "Senior Technophilosopher (contract)"
}

job "Tailscale" {
  company          = local.tailscale
  contract         = false
  days_worked      = 187
  end_date         = "2023-10-10"
  hide_from_resume = false
  highlights       = ["Founding the developer relations team", "Crafting engaging talks and posts to help people master Tailscale", "Mentorship and fostering growth of my coworkers"]
  leave_reason     = "position eliminated in re-org"
  locations        = [local.ottawa]
  salary           = annual_cad(203651)
  start_date       = "2023-04-06"
  title            = "Archmage of Infrastructure II"
}

job "Tailscale" {
  company          = local.tailscale
  contract         = false
  days_worked      = 401
  end_date         = "2023-04-06"
  hide_from_resume = false
  highlights       = ["The first developer relations person at Tailscale", "Public-facing content writing", "Public speaking", "Developing custom integration solutions and supporting them"]
  leave_reason     = "raise"
  locations        = [local.ottawa]
  salary           = annual_cad(147150)
  start_date       = "2022-03-01"
  title            = "Archmage of Infrastructure"
}

job "Tailscale" {
  company          = local.tailscale
  contract         = false
  days_between     = 0
  days_worked      = 442
  end_date         = "2022-03-01"
  hide_from_resume = false
  highlights       = ["Go programming", "SQL integrations", "Public-facing content writing", "Customer support"]
  leave_reason     = "raise"
  locations        = [local.montreal, local.ottawa]
  salary           = annual_cad(135000)
  start_date       = "2020-12-14"
  title            = "Software Designer"
}

job "Lightspeed POS" {
  company          = local.lightspeed_pos
  contract         = false
  days_between     = 48
  days_worked      = 540
  end_date         = "2020-11-27"
  hide_from_resume = false
  highlights       = ["Migration from cloud to cloud", "Work on the cloud platform initiative", "Crafting reliable infrastructure for clients of customers", "Creation of an internally consistent and extensible command line interface for internal tooling"]
  leave_reason     = "quit"
  locations        = [local.montreal_alt]
  salary = merge(annual_cad(115000), {
    stock = {
      amount        = 7500
      cliff_years   = 1
      kind          = "Options"
      liquid        = true
      vesting_years = 4
    }
  })
  start_date = "2019-05-06"
  title      = "Expert principal en fiabilité du site"
}

job "Heroku" {
  company          = local.heroku
  contract         = false
  days_between     = 0
  days_worked      = 480
  end_date         = "2019-03-08"
  hide_from_resume = false
  highlights       = ["JVM Application Metrics", "Go Runtime Metrics Agent", "Other backend fixes and improvements on Threshold Autoscaling and Threshold Alerting", "Public-facing blogpost writing"]
  leave_reason     = "quit"
  locations        = [local.mountain_view, local.bellevue]
  salary           = annual(150000)
  start_date       = "2017-11-13"
  title            = "Senior Software Engineer"
}

job "MBO Partners (Heroku)" {
  company          = local.mbo_partners_heroku
  contract         = true
  days_between     = 83
  days_worked      = 273
  end_date         = "2017-11-13"
  hide_from_resume = false
  highlights       = []
  leave_reason     = "hired"
  locations        = [local.mountain_view]
  salary           = hourly(120)
  start_date       = "2017-02-13"
  title            = "Consultant"
}

job "Backplane.io" {
  company          = local.backplane_io
  contract         = false
  days_between     = 21
  days_worked      = 90
  end_date         = "2016-11-22"
  hide_from_resume = false
  highlights       = ["Performance monitoring of production servers", "Continuous deployment and development in Go", "Learning a lot about HTTP/2 and load balancing"]
  leave_reason     = "terminated"
  locations        = [local.san_fransisco]
  salary = merge(annual(105000), {
    stock = {
      amount        = 85000
      cliff_years   = 1
      kind          = "Options"
      liquid        = false
      vesting_years = 4
    }
  })
  start_date = "2016-08-24"
  title      = "Software Engineer"
}

job "Pure Storage" {
  company          = local.pure_storage
  contract         = false
  days_between     = 3
  days_worked      = 121
  end_date         = "2016-08-03"
  hide_from_resume = false
  highlights       = ["Python 2 code maintenance", "Working with Foone"]
  leave_reason     = "quit"
  locations        = [local.mountain_view]
  salary = merge(annual(135000), {
    stock = {
      amount        = 5000
      cliff_years   = 1
      kind          = "Grant"
      liquid        = true
      vesting_years = 4
    }
  })
  start_date = "2016-04-04"
  title      = "Member of Technical Staff"
}

job "IMVU" {
  company          = local.imvu
  contract         = false
  days_between     = 1
  days_worked      = 24
  end_date         = "2016-04-01"
  hide_from_resume = false
  highlights       = []
  leave_reason     = "quit"
  locations        = [local.redwood_city]
  salary           = annual(105000)
  start_date       = "2016-03-08"
  title            = "Systems Administrator"
}

job "IMVU" {
  company          = local.imvu
  contract         = false
  days_between     = 49
  days_worked      = 343
  end_date         = "2016-03-07"
  hide_from_resume = false
  highlights       = ["Wrote up technical designs", "Implemented technical designs on an over 800 machine cluster", "Continuous learning of a lot of very powerful systems and improving upon them when it is needed"]
  leave_reason     = "demoted"
  locations        = [local.mountain_view]
  salary = merge(annual(125000), {
    stock = {
      amount        = 20000
      cliff_years   = 1
      kind          = "Options"
      liquid        = false
      vesting_years = 4
    }
  })
  start_date = "2015-03-30"
  title      = "Site Reliability Engineer"
}

job "VTCSecure" {
  company          = local.vtcsecure
  contract         = true
  days_between     = 12
  days_worked      = 105
  end_date         = "2015-02-09"
  hide_from_resume = false
  highlights       = ["Started groundwork for a dynamically scalable infrastructure on a project for helping the blind see things", "Developed a prototype of a new website for VTCSecure", "Education on best practices using Docker and CoreOS", "Learning Freeswitch"]
  leave_reason     = "contract not renewed"
  locations        = [local.mercer_island]
  salary           = hourly(90)
  start_date       = "2014-10-27"
  title            = "Consultant"
}

job "Appen" {
  company          = local.appen
  contract         = true
  days_between     = 21
  days_worked      = 28
  end_date         = "2014-10-15"
  hide_from_resume = false
  highlights       = ["Research and development on scalable Linux deployments on AWS via CoreOS and Docker", "Development of in-house tools to speed instance creation", "Laid groundwork on the creation and use of better tools for managing large clusters of CoreOS and Fleet machines"]
  leave_reason     = "contract not renewed"
  locations        = [local.mercer_island]
  salary           = hourly(90)
  start_date       = "2014-09-17"
  title            = "Consultant"
}

job "OpDemand" {
  company          = local.opdemand
  contract         = false
  days_between     = 189
  days_worked      = 44
  end_date         = "2014-08-27"
  hide_from_resume = true
  highlights       = ["Built new base image for Deis components", "Research and development on a new builder component"]
  leave_reason     = "terminated"
  locations        = [local.mercer_island]
  salary           = annual(35000)
  start_date       = "2014-07-14"
  title            = "Software Engineering Intern"
}

job "Symplicity" {
  company          = local.symplicity
  contract         = false
  days_worked      = 56
  end_date         = "2014-01-06"
  hide_from_resume = true
  highlights       = ["Python message queue processing"]
  leave_reason     = "terminated"
  locations        = [local.arlington]
  salary           = annual(50000)
  start_date       = "2013-11-11"
  title            = "Junior Systems Administrator"
}
