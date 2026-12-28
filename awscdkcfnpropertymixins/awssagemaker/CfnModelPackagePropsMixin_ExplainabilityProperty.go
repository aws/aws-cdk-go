package awssagemaker


// Contains explainability metrics for a model.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const explainabilityProperty: sagemaker.CfnModelPackagePropsMixin.ExplainabilityProperty = {
//     report: {
//       contentDigest: 'contentDigest',
//       contentType: 'contentType',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-explainability.html
//
type CfnModelPackagePropsMixin_ExplainabilityProperty struct {
	// The explainability report for a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-explainability.html#cfn-sagemaker-modelpackage-explainability-report
	//
	Report interface{} `field:"optional" json:"report" yaml:"report"`
}

