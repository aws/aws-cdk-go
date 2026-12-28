package awss3objectlambda


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_s3objectlambda as s3objectlambda } from '@aws-cdk/cfn-property-mixins';
//   const policyStatusProperty: s3objectlambda.CfnAccessPointPropsMixin.PolicyStatusProperty = {
//     isPublic: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3objectlambda-accesspoint-policystatus.html
//
type CfnAccessPointPropsMixin_PolicyStatusProperty struct {
	// Specifies whether the Object lambda Access Point Policy is Public or not.
	//
	// Object lambda Access Points are private by default.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3objectlambda-accesspoint-policystatus.html#cfn-s3objectlambda-accesspoint-policystatus-ispublic
	//
	IsPublic interface{} `field:"optional" json:"isPublic" yaml:"isPublic"`
}

