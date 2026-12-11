package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnInferenceRouterPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnInferenceRouterMixinProps := &CfnInferenceRouterMixinProps{
//   	InferenceRouterName: jsii.String("inferenceRouterName"),
//   	RoutingTargets: &[]interface{}{
//   		&RoutingTargetProperty{
//   			AsyncInferenceConfig: &AsyncInferenceConfigProperty{
//   				ClientConfig: &AsyncInferenceClientConfigProperty{
//   					MaxTimeInBacklogSeconds: jsii.Number(123),
//   				},
//   				OutputConfig: &AsyncInferenceOutputConfigProperty{
//   					KmsKeyId: jsii.String("kmsKeyId"),
//   					NotificationConfig: &AsyncInferenceNotificationConfigProperty{
//   						ErrorTopic: jsii.String("errorTopic"),
//   						SuccessTopic: jsii.String("successTopic"),
//   					},
//   					S3FailurePath: jsii.String("s3FailurePath"),
//   					S3OutputPath: jsii.String("s3OutputPath"),
//   				},
//   			},
//   			Destinations: &[]interface{}{
//   				&DestinationProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//   				},
//   			},
//   			Name: jsii.String("name"),
//   			RoutingPreference: jsii.String("routingPreference"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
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

