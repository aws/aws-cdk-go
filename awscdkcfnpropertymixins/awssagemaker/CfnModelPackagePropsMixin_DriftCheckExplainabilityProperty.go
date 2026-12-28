package awssagemaker


// Represents the drift check explainability baselines that can be used when the model monitor is set using the model package.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const driftCheckExplainabilityProperty: sagemaker.CfnModelPackagePropsMixin.DriftCheckExplainabilityProperty = {
//     configFile: {
//       contentDigest: 'contentDigest',
//       contentType: 'contentType',
//       s3Uri: 's3Uri',
//     },
//     constraints: {
//       contentDigest: 'contentDigest',
//       contentType: 'contentType',
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckexplainability.html
//
type CfnModelPackagePropsMixin_DriftCheckExplainabilityProperty struct {
	// The explainability config file for the model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckexplainability.html#cfn-sagemaker-modelpackage-driftcheckexplainability-configfile
	//
	ConfigFile interface{} `field:"optional" json:"configFile" yaml:"configFile"`
	// The drift check explainability constraints.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelpackage-driftcheckexplainability.html#cfn-sagemaker-modelpackage-driftcheckexplainability-constraints
	//
	Constraints interface{} `field:"optional" json:"constraints" yaml:"constraints"`
}

