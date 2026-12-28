package awsses


// The reputation policy for the tenant.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   const reputationPolicyProperty: ses.CfnTenantPropsMixin.ReputationPolicyProperty = {
//     reputationEntityPolicy: 'reputationEntityPolicy',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-tenant-reputationpolicy.html
//
type CfnTenantPropsMixin_ReputationPolicyProperty struct {
	// The ARN of an SES-managed reputation policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ses-tenant-reputationpolicy.html#cfn-ses-tenant-reputationpolicy-reputationentitypolicy
	//
	ReputationEntityPolicy *string `field:"optional" json:"reputationEntityPolicy" yaml:"reputationEntityPolicy"`
}

