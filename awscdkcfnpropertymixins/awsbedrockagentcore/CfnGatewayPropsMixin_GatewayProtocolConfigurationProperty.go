package awsbedrockagentcore


// The protocol configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   gatewayProtocolConfigurationProperty := &GatewayProtocolConfigurationProperty{
//   	Mcp: &MCPGatewayConfigurationProperty{
//   		DisableMcpListToolsPagination: jsii.Boolean(false),
//   		Instructions: jsii.String("instructions"),
//   		SearchType: jsii.String("searchType"),
//   		SessionConfiguration: &SessionConfigurationProperty{
//   			SessionTimeoutInSeconds: jsii.Number(123),
//   		},
//   		StreamingConfiguration: &StreamingConfigurationProperty{
//   			EnableResponseStreaming: jsii.Boolean(false),
//   		},
//   		SupportedVersions: &[]*string{
//   			jsii.String("supportedVersions"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayprotocolconfiguration.html
//
type CfnGatewayPropsMixin_GatewayProtocolConfigurationProperty struct {
	// The gateway protocol configuration for MCP.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-bedrockagentcore-gateway-gatewayprotocolconfiguration.html#cfn-bedrockagentcore-gateway-gatewayprotocolconfiguration-mcp
	//
	Mcp interface{} `field:"optional" json:"mcp" yaml:"mcp"`
}

