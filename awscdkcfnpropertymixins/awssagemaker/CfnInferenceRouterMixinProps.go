package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnInferenceRouterPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnInferenceRouterMixinProps: sagemaker.CfnInferenceRouterMixinProps = {
//     inferenceRouterName: 'inferenceRouterName',
//     routingTargets: [{
//       asyncInferenceConfig: {
//         clientConfig: {
//           maxTimeInBacklogSeconds: 123,
//         },
//         outputConfig: {
//           kmsKeyId: 'kmsKeyId',
//           notificationConfig: {
//             errorTopic: 'errorTopic',
//             successTopic: 'successTopic',
//           },
//           s3FailurePath: 's3FailurePath',
//           s3OutputPath: 's3OutputPath',
//         },
//       },
//       destinations: [{
//         resourceArn: 'resourceArn',
//       }],
//       name: 'name',
//       routingPreference: 'routingPreference',
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html
//
type CfnInferenceRouterMixinProps struct {
	// The name of the Inference Router.
	//
	// Unique per account per Region, case-sensitive. If you don't specify a name, CloudFormation generates one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-inferenceroutername
	//
	InferenceRouterName *string `field:"optional" json:"inferenceRouterName" yaml:"inferenceRouterName"`
	// The routing targets of the Inference Router.
	//
	// An update replaces the full list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-routingtargets
	//
	RoutingTargets interface{} `field:"optional" json:"routingTargets" yaml:"routingTargets"`
	// Tags to associate with the Inference Router.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

