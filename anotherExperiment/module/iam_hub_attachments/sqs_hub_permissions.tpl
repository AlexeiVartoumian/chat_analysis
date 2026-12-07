{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Action": [
                "sqs:ReceiveMessage",
                "sqs:DeleteMessage",
                "sqs:GetQueueAttributes",
                "sqs:SendMessage",
                "sqs:ChangeMessageVisibility"
            ],
            "Resource": [
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_deadletter_arn}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_deed}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_work}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_orac}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_smart}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_bambi}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_workaworka}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_green}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_ash}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_brez}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_recruit}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_tailor}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_rip}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_pin}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_zoho}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_jazz}",
                "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_dov}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_gem}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_vite}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_home}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_pers}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_kek}",
                 "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_hrm}",
                  "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_mana}",
                  "arn:aws:sqs:eu-west-2:${aws_account}:${sqs_workflow_coordinator_sf}"
            ]
        }
    ]
}