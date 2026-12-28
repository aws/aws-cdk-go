package awss3


// The container element for a bucket's policy status.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3 as s3 } from '@aws-cdk/cfn-property-mixins';
//   const policyStatusProperty: s3.CfnMultiRegionAccessPointPolicyPropsMixin.PolicyStatusProperty = {
//     isPublic: 'isPublic',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-multiregionaccesspointpolicy-policystatus.html
//
type CfnMultiRegionAccessPointPolicyPropsMixin_PolicyStatusProperty struct {
	// The policy status for this bucket.
	//
	// `TRUE` indicates that this bucket is public. `FALSE` indicates that the bucket is not public.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3-multiregionaccesspointpolicy-policystatus.html#cfn-s3-multiregionaccesspointpolicy-policystatus-ispublic
	//
	IsPublic *string `field:"optional" json:"isPublic" yaml:"isPublic"`
}

