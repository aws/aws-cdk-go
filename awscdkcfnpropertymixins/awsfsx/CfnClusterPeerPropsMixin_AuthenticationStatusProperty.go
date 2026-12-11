package awsfsx


// The authentication status of the cluster peer relationship in ONTAP.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   authenticationStatusProperty := &AuthenticationStatusProperty{
//   	InUse: jsii.String("inUse"),
//   	State: jsii.String("state"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-clusterpeer-authenticationstatus.html
//
type CfnClusterPeerPropsMixin_AuthenticationStatusProperty struct {
	// The authentication method in use, for example ok.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-clusterpeer-authenticationstatus.html#cfn-fsx-clusterpeer-authenticationstatus-inuse
	//
	InUse *string `field:"optional" json:"inUse" yaml:"inUse"`
	// The authentication state, for example ok.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-clusterpeer-authenticationstatus.html#cfn-fsx-clusterpeer-authenticationstatus-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
}

