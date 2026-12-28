{
    "Version": "2012-10-17",
    "Statement": [     
        {
            "Effect": "Allow",
            "Action": [
                "dynamodb:UpdateItem",
                "dynamodb:DescribeTable",
                "dynamodb:Scan",
                "dynamodb:PutItem",
                "dynamodb:Query",
                "dynamodb:DeleteItem",
                "dynamodb:GetItem",
                "dynamodb:GetRecords",
                "dynamodb:GetShardIterator",
                "dynamodb:DescribeStream",
                "dynamodb:ListStreams"
            ],
            "Resource": [
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${filepool_table}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${filepool_table}/index/status-index",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${filepool_table_deed}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_deed}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${filepool_table_deed }/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${file_pool_table_ash}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${file_pool_table_ash}/index/status-index",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${file_pool_table_green}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${file_pool_table_green}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_work}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_work}/index/status-index",
                

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_lev}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_lev}/index/status-index",
                "${account_pool_table_stream_lev_arn}",
                
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_orac}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_orac}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_smart}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_smart}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_bambi}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_bambi}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_workaworka}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_workaworka}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_icim}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_icim}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_adzu}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_adzu}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_cvlib}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_cvlib}/index/status-index",

                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_total}",
                "arn:aws:dynamodb:eu-west-2:${hub_account}:table/${accountpool_table_total}/index/status-index"


                
            ]
        }
    ]
}
