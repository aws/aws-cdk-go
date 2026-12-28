package awsroute53


// A complex type that contains information about a configuration for DNS query logging.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const queryLoggingConfigProperty: route53.CfnHostedZonePropsMixin.QueryLoggingConfigProperty = {
//     cloudWatchLogsLogGroupArn: 'cloudWatchLogsLogGroupArn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-queryloggingconfig.html
//
type CfnHostedZonePropsMixin_QueryLoggingConfigProperty struct {
	// The Amazon Resource Name (ARN) of the CloudWatch Logs log group that Amazon Route 53 is publishing logs to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-queryloggingconfig.html#cfn-route53-hostedzone-queryloggingconfig-cloudwatchlogsloggrouparn
	//
	CloudWatchLogsLogGroupArn interface{} `field:"optional" json:"cloudWatchLogsLogGroupArn" yaml:"cloudWatchLogsLogGroupArn"`
}

