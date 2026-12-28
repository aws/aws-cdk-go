package awsroute53profiles


// Properties for CfnProfileResourceAssociationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53profiles as route53profiles } from '@aws-cdk/cfn-property-mixins';
//   const cfnProfileResourceAssociationMixinProps: route53profiles.CfnProfileResourceAssociationMixinProps = {
//     name: 'name',
//     profileId: 'profileId',
//     resourceArn: 'resourceArn',
//     resourceProperties: 'resourceProperties',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53profiles-profileresourceassociation.html
//
type CfnProfileResourceAssociationMixinProps struct {
	// Name of the Profile resource association.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53profiles-profileresourceassociation.html#cfn-route53profiles-profileresourceassociation-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Profile ID of the Profile that the resources are associated with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53profiles-profileresourceassociation.html#cfn-route53profiles-profileresourceassociation-profileid
	//
	ProfileId *string `field:"optional" json:"profileId" yaml:"profileId"`
	// The Amazon Resource Name (ARN) of the resource association.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53profiles-profileresourceassociation.html#cfn-route53profiles-profileresourceassociation-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
	// If the DNS resource is a DNS Firewall rule group, this indicates the priority.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53profiles-profileresourceassociation.html#cfn-route53profiles-profileresourceassociation-resourceproperties
	//
	ResourceProperties *string `field:"optional" json:"resourceProperties" yaml:"resourceProperties"`
}

