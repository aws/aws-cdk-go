package awssagemaker


// A named logical model within the Inference Router.
//
// Callers pass Name on the inference request to select which model serves it.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   routingTargetProperty := &RoutingTargetProperty{
//   	Destinations: &[]interface{}{
//   		&DestinationProperty{
//   			ResourceArn: jsii.String("resourceArn"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	AsyncInferenceConfig: &AsyncInferenceConfigProperty{
//   		OutputConfig: &AsyncInferenceOutputConfigProperty{
//   			S3FailurePath: jsii.String("s3FailurePath"),
//   			S3OutputPath: jsii.String("s3OutputPath"),
//
//   			// the properties below are optional
//   			KmsKeyId: jsii.String("kmsKeyId"),
//   			NotificationConfig: &AsyncInferenceNotificationConfigProperty{
//   				ErrorTopic: jsii.String("errorTopic"),
//   				SuccessTopic: jsii.String("successTopic"),
//   			},
//   		},
//
//   		// the properties below are optional
//   		ClientConfig: &AsyncInferenceClientConfigProperty{
//   			MaxTimeInBacklogSeconds: jsii.Number(123),
//   		},
//   	},
//   	RoutingPreference: jsii.String("routingPreference"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-routingtarget.html
//
type CfnInferenceRouter_RoutingTargetProperty struct {
	// The endpoints and inference components that serve this routing target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-routingtarget.html#cfn-sagemaker-inferencerouter-routingtarget-destinations
	//
	Destinations interface{} `field:"required" json:"destinations" yaml:"destinations"`
	// The logical model name a caller passes at invoke time.
	//
	// Unique within an Inference Router.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-routingtarget.html#cfn-sagemaker-inferencerouter-routingtarget-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// Set this when the routing target's destinations are asynchronous inference endpoints.
	//
	// A routing target without it serves real-time requests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-routingtarget.html#cfn-sagemaker-inferencerouter-routingtarget-asyncinferenceconfig
	//
	AsyncInferenceConfig interface{} `field:"optional" json:"asyncInferenceConfig" yaml:"asyncInferenceConfig"`
	// How the router prefers this routing target's destinations.
	//
	// LocalRegionFirst (the default) uses destinations in the router's Region first, then the others, each group in the order listed. InstancePoolOrder, for asynchronous routing targets only, tries destinations in order of the best instance pool they can serve from now. In both, degraded destinations are used after the others. If omitted, LocalRegionFirst is used and returned.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-routingtarget.html#cfn-sagemaker-inferencerouter-routingtarget-routingpreference
	//
	RoutingPreference *string `field:"optional" json:"routingPreference" yaml:"routingPreference"`
}

