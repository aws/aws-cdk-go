package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnInferenceRouter`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnInferenceRouterProps := &CfnInferenceRouterProps{
//   	RoutingTargets: &[]interface{}{
//   		&RoutingTargetProperty{
//   			Destinations: &[]interface{}{
//   				&DestinationProperty{
//   					ResourceArn: jsii.String("resourceArn"),
//   				},
//   			},
//   			Name: jsii.String("name"),
//
//   			// the properties below are optional
//   			AsyncInferenceConfig: &AsyncInferenceConfigProperty{
//   				OutputConfig: &AsyncInferenceOutputConfigProperty{
//   					S3FailurePath: jsii.String("s3FailurePath"),
//   					S3OutputPath: jsii.String("s3OutputPath"),
//
//   					// the properties below are optional
//   					KmsKeyId: jsii.String("kmsKeyId"),
//   					NotificationConfig: &AsyncInferenceNotificationConfigProperty{
//   						ErrorTopic: jsii.String("errorTopic"),
//   						SuccessTopic: jsii.String("successTopic"),
//   					},
//   				},
//
//   				// the properties below are optional
//   				ClientConfig: &AsyncInferenceClientConfigProperty{
//   					MaxTimeInBacklogSeconds: jsii.Number(123),
//   				},
//   			},
//   			RoutingPreference: jsii.String("routingPreference"),
//   		},
//   	},
//
//   	// the properties below are optional
//   	InferenceRouterName: jsii.String("inferenceRouterName"),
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
type CfnInferenceRouterProps struct {
	// The routing targets of the Inference Router.
	//
	// An update replaces the full list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-routingtargets
	//
	RoutingTargets interface{} `field:"required" json:"routingTargets" yaml:"routingTargets"`
	// The name of the Inference Router.
	//
	// Unique per account per Region, case-sensitive. If you don't specify a name, CloudFormation generates one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-inferenceroutername
	//
	InferenceRouterName *string `field:"optional" json:"inferenceRouterName" yaml:"inferenceRouterName"`
	// Tags to associate with the Inference Router.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-inferencerouter.html#cfn-sagemaker-inferencerouter-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

