package awsobservabilityadmin


// The provider-specific configuration of the connector.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   connectorConfigurationProperty := &ConnectorConfigurationProperty{
//   	Azure: &AzureConnectorConfigurationProperty{
//   		ClientIdentifier: jsii.String("clientIdentifier"),
//   		TenantIdentifier: jsii.String("tenantIdentifier"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-connectorconfiguration.html
//
type CfnConnectorPropsMixin_ConnectorConfigurationProperty struct {
	// The Azure tenant and application the connector authenticates as.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-observabilityadmin-connector-connectorconfiguration.html#cfn-observabilityadmin-connector-connectorconfiguration-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
}

