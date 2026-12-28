package awssagemaker


// A channel of input data for an AI workload configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const aIWorkloadInputDataConfigProperty: sagemaker.CfnAIWorkloadConfigPropsMixin.AIWorkloadInputDataConfigProperty = {
//     channelName: 'channelName',
//     dataSource: {
//       s3DataSource: {
//         s3Uri: 's3Uri',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloadinputdataconfig.html
//
type CfnAIWorkloadConfigPropsMixin_AIWorkloadInputDataConfigProperty struct {
	// The logical name for the data channel.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloadinputdataconfig.html#cfn-sagemaker-aiworkloadconfig-aiworkloadinputdataconfig-channelname
	//
	ChannelName *string `field:"optional" json:"channelName" yaml:"channelName"`
	// The data source for an AI workload input data channel.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-aiworkloadconfig-aiworkloadinputdataconfig.html#cfn-sagemaker-aiworkloadconfig-aiworkloadinputdataconfig-datasource
	//
	DataSource interface{} `field:"optional" json:"dataSource" yaml:"dataSource"`
}

