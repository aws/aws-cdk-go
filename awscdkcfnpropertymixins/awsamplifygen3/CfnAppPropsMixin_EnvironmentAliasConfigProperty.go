package awsamplifygen3


// How the environment alias routes traffic.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   environmentAliasConfigProperty := &EnvironmentAliasConfigProperty{
//   	RoutingMode: jsii.String("routingMode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentaliasconfig.html
//
type CfnAppPropsMixin_EnvironmentAliasConfigProperty struct {
	// The routing mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-environmentaliasconfig.html#cfn-amplifygen3-app-environmentaliasconfig-routingmode
	//
	RoutingMode *string `field:"optional" json:"routingMode" yaml:"routingMode"`
}

