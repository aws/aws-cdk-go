package awssagemaker


// How the Inference Router submits a request to a destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   asyncInferenceClientConfigProperty := &AsyncInferenceClientConfigProperty{
//   	MaxTimeInBacklogSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceclientconfig.html
//
type CfnInferenceRouterPropsMixin_AsyncInferenceClientConfigProperty struct {
	// How long, in seconds, a request can wait for a destination to pick it up before it expires.
	//
	// The default is 900.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceclientconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceclientconfig-maxtimeinbacklogseconds
	//
	MaxTimeInBacklogSeconds *float64 `field:"optional" json:"maxTimeInBacklogSeconds" yaml:"maxTimeInBacklogSeconds"`
}

