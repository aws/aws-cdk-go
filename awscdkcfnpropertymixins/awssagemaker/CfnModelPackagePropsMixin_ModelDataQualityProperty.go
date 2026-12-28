package awssagemaker


// Data quality constraints and statistics for a model.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelDataQualityProperty: sagemaker.CfnModelPackagePropsMixin.ModelDataQualityProperty = {
//     constraints: {
//       contentDigest: 'contentDigest',
//       contentType: 'contentType',
//       s3Uri: 's3Uri',
//     },
//     statistics: {
//       contentDigest: 'contentDigest',
//       contentType: 'contentType',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modeldataquality.html
//
type CfnModelPackagePropsMixin_ModelDataQualityProperty struct {
	// Data quality constraints for a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modeldataquality.html#cfn-sagemaker-modelpackage-modeldataquality-constraints
	//
	Constraints interface{} `field:"optional" json:"constraints" yaml:"constraints"`
	// Data quality statistics for a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modeldataquality.html#cfn-sagemaker-modelpackage-modeldataquality-statistics
	//
	Statistics interface{} `field:"optional" json:"statistics" yaml:"statistics"`
}

