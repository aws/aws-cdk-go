package awsobservabilityadmin


// The Azure tenant and application the connector authenticates as.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   azureConnectorConfigurationProperty := &AzureConnectorConfigurationProperty{
//   	ClientIdentifier: jsii.String("clientIdentifier"),
//   	TenantIdentifier: jsii.String("tenantIdentifier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureconnectorconfiguration.html
//
type CfnConnectorPropsMixin_AzureConnectorConfigurationProperty struct {
	// The client ID of the Azure application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureconnectorconfiguration.html#cfn-observabilityadmin-connector-azureconnectorconfiguration-clientidentifier
	//
	ClientIdentifier *string `field:"optional" json:"clientIdentifier" yaml:"clientIdentifier"`
	// The Azure tenant ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-azureconnectorconfiguration.html#cfn-observabilityadmin-connector-azureconnectorconfiguration-tenantidentifier
	//
	TenantIdentifier *string `field:"optional" json:"tenantIdentifier" yaml:"tenantIdentifier"`
}

