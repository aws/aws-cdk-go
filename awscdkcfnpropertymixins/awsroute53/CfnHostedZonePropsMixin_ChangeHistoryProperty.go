package awsroute53


// The change history feature of a hosted zone.
//
// This complex type is read-only and reports whether change history is enabled and, when enabled, the earliest time the hosted zone's change history can be read from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const changeHistoryProperty: route53.CfnHostedZonePropsMixin.ChangeHistoryProperty = {
//     retentionStartsAt: 'retentionStartsAt',
//     status: 'status',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changehistory.html
//
type CfnHostedZonePropsMixin_ChangeHistoryProperty struct {
	// The earliest time the hosted zone's change history can be read from, as an ISO 8601 timestamp.
	//
	// Present only when ``Status`` is ``ENABLED``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changehistory.html#cfn-route53-hostedzone-changehistory-retentionstartsat
	//
	RetentionStartsAt *string `field:"optional" json:"retentionStartsAt" yaml:"retentionStartsAt"`
	// Whether change history is enabled for the hosted zone.
	//
	// Valid values are ``ENABLED`` and ``DISABLED``.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-changehistory.html#cfn-route53-hostedzone-changehistory-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

