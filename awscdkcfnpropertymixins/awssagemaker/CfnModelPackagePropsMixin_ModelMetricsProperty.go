package awssagemaker


// Contains metrics captured from a model.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelMetricsProperty: sagemaker.CfnModelPackagePropsMixin.ModelMetricsProperty = {
//     bias: {
//       postTrainingReport: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       preTrainingReport: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       report: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//     },
//     explainability: {
//       report: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//     },
//     modelDataQuality: {
//       constraints: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       statistics: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//     },
//     modelQuality: {
//       constraints: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       statistics: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelmetrics.html
//
type CfnModelPackagePropsMixin_ModelMetricsProperty struct {
	// Metrics that measure bias in a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelmetrics.html#cfn-sagemaker-modelpackage-modelmetrics-bias
	//
	Bias interface{} `field:"optional" json:"bias" yaml:"bias"`
	// Metrics that help explain a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelmetrics.html#cfn-sagemaker-modelpackage-modelmetrics-explainability
	//
	Explainability interface{} `field:"optional" json:"explainability" yaml:"explainability"`
	// Metrics that measure the quality of the input data for a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelmetrics.html#cfn-sagemaker-modelpackage-modelmetrics-modeldataquality
	//
	ModelDataQuality interface{} `field:"optional" json:"modelDataQuality" yaml:"modelDataQuality"`
	// Metrics that measure the quality of a model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-modelmetrics.html#cfn-sagemaker-modelpackage-modelmetrics-modelquality
	//
	ModelQuality interface{} `field:"optional" json:"modelQuality" yaml:"modelQuality"`
}

