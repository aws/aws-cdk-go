package awssagemaker


// The dataset configuration for an AI workload.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const aIDatasetConfigProperty: sagemaker.CfnAIWorkloadConfigPropsMixin.AIDatasetConfigProperty = {
//     inputDataConfig: [{
//       channelName: 'channelName',
//       dataSource: {
//         s3DataSource: {
//           s3Uri: 's3Uri',
//         },
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aidatasetconfig.html
//
type CfnAIWorkloadConfigPropsMixin_AIDatasetConfigProperty struct {
	// An array of input data channel configurations for the workload.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aidatasetconfig.html#cfn-sagemaker-aiworkloadconfig-aidatasetconfig-inputdataconfig
	//
	InputDataConfig interface{} `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
}

