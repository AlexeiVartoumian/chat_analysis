
resource "aws_sqs_queue" "sqs_hub_requests" {
  name                      = "workflow-cordinator-test"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}


resource "aws_sqs_queue" "sqs_hub_requests_deed" {
  name                      = "workflow-cordinator-deed"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_work" {
  name                      = "workflow-cordinator-work"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_lev" {
  name                      = "workflow-cordinator-lev"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}


resource "aws_sqs_queue" "deadletter_requests" {
  name                      = "workflow-deadletter-test"
  delay_seconds             = 0
  max_message_size          = 2048
  message_retention_seconds = 1209600
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_orac" {
  name                      = "workflow-cordinator-orac"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_smart" {
  name                      = "workflow-cordinator-smart"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_bambi" {
  name                      = "workflow-cordinator-bambi"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_workaworka" {
  name                      = "workflow-cordinator-workaworka"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_green" {
  name                      = "workflow-cordinator-green"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_ash" {
  name                      = "workflow-cordinator-ash"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_brez" {
  name                      = "workflow-cordinator-brez"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}
resource "aws_sqs_queue" "sqs_hub_requests_recruit" {
  name                      = "workflow-cordinator-recruit"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_tailor" {
  name                      = "workflow-cordinator-tailor"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}
resource "aws_sqs_queue" "sqs_hub_requests_rip" {
  name                      = "workflow-cordinator-rip"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_pin" {
  name                      = "workflow-cordinator-pin"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_zoho" {
  name                      = "workflow-cordinator-zoho"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_jazz" {
  name                      = "workflow-cordinator-jazz"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_dov" {
  name                      = "workflow-cordinator-dov"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_gem" {
  name                      = "workflow-cordinator-gem"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_vite" {
  name                      = "workflow-cordinator-vite"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_home" {
  name                      = "workflow-cordinator-home"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_pers" {
  name                      = "workflow-cordinator-pers"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_kek" {
  name                      = "workflow-cordinator-kek"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_mana" {
  name                      = "workflow-cordinator-mana"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_hrm" {
  name                      = "workflow-cordinator-hrm"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_sf" {
  name                      = "workflow-cordinator-sf"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_icim" {
  name                      = "workflow-cordinator-icim"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}

resource "aws_sqs_queue" "sqs_hub_requests_cvlib" {
  name                      = "workflow-cordinator-cvlib"
  delay_seconds             = 90
  max_message_size          = 2048
  message_retention_seconds = 86400
  receive_wait_time_seconds = 10
  visibility_timeout_seconds = 1500
  tags = {
    Environment = "production"
  }
}



resource "aws_sqs_queue_policy" "sqs_hub_requests"{
    queue_url = aws_sqs_queue.sqs_hub_requests.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_deed"{
    queue_url = aws_sqs_queue.sqs_hub_requests_deed.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests.name
    })
}

resource "aws_sqs_queue_policy" "sqs_deadletter_requests"{
    queue_url = aws_sqs_queue.deadletter_requests.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.deadletter_requests.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_work"{
    queue_url = aws_sqs_queue.sqs_hub_requests_work.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_work.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_lev"{
    queue_url = aws_sqs_queue.sqs_hub_requests_lev.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_lev.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_orac"{
    queue_url = aws_sqs_queue.sqs_hub_requests_orac.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_orac.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_smart"{
    queue_url = aws_sqs_queue.sqs_hub_requests_smart.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_smart.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_bambi"{
    queue_url = aws_sqs_queue.sqs_hub_requests_bambi.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_bambi.name
    })
}



resource "aws_sqs_queue_policy" "sqs_hub_requests_workaworka"{
    queue_url = aws_sqs_queue.sqs_hub_requests_workaworka.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_workaworka.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_green"{
    queue_url = aws_sqs_queue.sqs_hub_requests_green.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_green.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_ash"{
    queue_url = aws_sqs_queue.sqs_hub_requests_ash.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_ash.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_brez"{
    queue_url = aws_sqs_queue.sqs_hub_requests_brez.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_brez.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_recruit"{
    queue_url = aws_sqs_queue.sqs_hub_requests_recruit.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_recruit.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_tailor"{
    queue_url = aws_sqs_queue.sqs_hub_requests_tailor.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_tailor.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_rip"{
    queue_url = aws_sqs_queue.sqs_hub_requests_rip.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_rip.name
    })
}
resource "aws_sqs_queue_policy" "sqs_hub_requests_pin"{
    queue_url = aws_sqs_queue.sqs_hub_requests_pin.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_pin.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_zoho"{
    queue_url = aws_sqs_queue.sqs_hub_requests_zoho.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_zoho.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_jazz"{
    queue_url = aws_sqs_queue.sqs_hub_requests_jazz.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_jazz.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_dov"{
    queue_url = aws_sqs_queue.sqs_hub_requests_dov.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_dov.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_gem"{
    queue_url = aws_sqs_queue.sqs_hub_requests_gem.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_gem.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_vite"{
    queue_url = aws_sqs_queue.sqs_hub_requests_vite.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_vite.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_home"{
    queue_url = aws_sqs_queue.sqs_hub_requests_home.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_home.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_pers"{
    queue_url = aws_sqs_queue.sqs_hub_requests_pers.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_pers.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_kek"{
    queue_url = aws_sqs_queue.sqs_hub_requests_kek.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_kek.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_hrm"{
    queue_url = aws_sqs_queue.sqs_hub_requests_hrm.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_hrm.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_sf"{
    queue_url = aws_sqs_queue.sqs_hub_requests_sf.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_sf.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_mana"{
    queue_url = aws_sqs_queue.sqs_hub_requests_mana.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_mana.name
    })
}

resource "aws_sqs_queue_policy" "sqs_hub_requests_cvlib"{
    queue_url = aws_sqs_queue.sqs_hub_requests_cvlib.id
    policy = templatefile("${path.module}/sqs_access.tpl" ,{
        aws_account  = data.aws_caller_identity.current.account_id
        sqs_queuename  = aws_sqs_queue.sqs_hub_requests_cvlib.name
    })
}