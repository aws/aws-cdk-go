package awsroute53resolver


// Properties for CfnResolverDNSSECConfigPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53resolver as route53resolver } from '@aws-cdk/cfn-property-mixins';
//   const cfnResolverDNSSECConfigMixinProps: route53resolver.CfnResolverDNSSECConfigMixinProps = {
//     resourceId: 'resourceId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-resolverdnssecconfig.html
//
type CfnResolverDNSSECConfigMixinProps struct {
	// The ID of the virtual private cloud (VPC) that you're configuring the DNSSEC validation status for.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-resolverdnssecconfig.html#cfn-route53resolver-resolverdnssecconfig-resourceid
	//
	ResourceId *string `field:"optional" json:"resourceId" yaml:"resourceId"`
}

