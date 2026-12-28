package awssagemaker


// Represents the drift check baselines that can be used when the model monitor is set using the model package.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const driftCheckBaselinesProperty: sagemaker.CfnModelPackagePropsMixin.DriftCheckBaselinesProperty = {
//     bias: {
//       configFile: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       postTrainingConstraints: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       preTrainingConstraints: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//     },
//     explainability: {
//       configFile: {
//         contentDigest: 'contentDigest',
//         contentType: 'contentType',
//         s3Uri: 's3Uri',
//       },
//       constraints: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckbaselines.html
//
type CfnModelPackagePropsMixin_DriftCheckBaselinesProperty struct {
	// Represents the drift check bias baselines that can be used when the model monitor is set using the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckbaselines.html#cfn-sagemaker-modelpackage-driftcheckbaselines-bias
	//
	Bias interface{} `field:"optional" json:"bias" yaml:"bias"`
	// Represents the drift check explainability baselines that can be used when the model monitor is set using the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckbaselines.html#cfn-sagemaker-modelpackage-driftcheckbaselines-explainability
	//
	Explainability interface{} `field:"optional" json:"explainability" yaml:"explainability"`
	// Represents the drift check model data quality baselines that can be used when the model monitor is set using the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckbaselines.html#cfn-sagemaker-modelpackage-driftcheckbaselines-modeldataquality
	//
	ModelDataQuality interface{} `field:"optional" json:"modelDataQuality" yaml:"modelDataQuality"`
	// Represents the drift check model quality baselines that can be used when the model monitor is set using the model package.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckbaselines.html#cfn-sagemaker-modelpackage-driftcheckbaselines-modelquality
	//
	ModelQuality interface{} `field:"optional" json:"modelQuality" yaml:"modelQuality"`
}

