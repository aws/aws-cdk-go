package awsroute53


// A complex type that contains an optional comment about your hosted zone.
//
// If you don't want to specify a comment, omit both the `HostedZoneConfig` and `Comment` elements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   const hostedZoneConfigProperty: route53.CfnHostedZonePropsMixin.HostedZoneConfigProperty = {
//     comment: 'comment',
//     hostedZoneTier: 'hostedZoneTier',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzoneconfig.html
//
type CfnHostedZonePropsMixin_HostedZoneConfigProperty struct {
	// Any comments that you want to include about the hosted zone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzoneconfig.html#cfn-route53-hostedzone-hostedzoneconfig-comment
	//
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
	// The service tier of the hosted zone.
	//
	// Specify ``ADVANCED`` for the advanced tier; specify ``STANDARD`` or omit the property for the standard tier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53-hostedzone-hostedzoneconfig.html#cfn-route53-hostedzone-hostedzoneconfig-hostedzonetier
	//
	HostedZoneTier *string `field:"optional" json:"hostedZoneTier" yaml:"hostedZoneTier"`
}

