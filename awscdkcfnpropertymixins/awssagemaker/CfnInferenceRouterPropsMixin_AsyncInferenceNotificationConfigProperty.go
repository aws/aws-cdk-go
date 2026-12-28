package awssagemaker


// The SNS topics the Inference Router publishes a completion to.
//
// The notification carries the location of the result, not the result.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const asyncInferenceNotificationConfigProperty: sagemaker.CfnInferenceRouterPropsMixin.AsyncInferenceNotificationConfigProperty = {
//     errorTopic: 'errorTopic',
//     successTopic: 'successTopic',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferencenotificationconfig.html
//
type CfnInferenceRouterPropsMixin_AsyncInferenceNotificationConfigProperty struct {
	// The ARN of a standard (not FIFO) SNS topic to notify when a request fails.
	//
	// It can be in any Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferencenotificationconfig.html#cfn-sagemaker-inferencerouter-asyncinferencenotificationconfig-errortopic
	//
	ErrorTopic *string `field:"optional" json:"errorTopic" yaml:"errorTopic"`
	// The ARN of a standard (not FIFO) SNS topic to notify when a request succeeds.
	//
	// It can be in any Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferencenotificationconfig.html#cfn-sagemaker-inferencerouter-asyncinferencenotificationconfig-successtopic
	//
	SuccessTopic *string `field:"optional" json:"successTopic" yaml:"successTopic"`
}

