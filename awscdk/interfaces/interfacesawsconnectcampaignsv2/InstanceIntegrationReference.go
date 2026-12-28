package interfacesawsconnectcampaignsv2


// A reference to a InstanceIntegration resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   instanceIntegrationReference := &InstanceIntegrationReference{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	IntegrationArn: jsii.String("integrationArn"),
//   }
//
type InstanceIntegrationReference struct {
	// The ConnectInstanceId of the InstanceIntegration resource.
	ConnectInstanceId *string `field:"required" json:"connectInstanceId" yaml:"connectInstanceId"`
	// The IntegrationArn of the InstanceIntegration resource.
	IntegrationArn *string `field:"required" json:"integrationArn" yaml:"integrationArn"`
}

