package awstransfer


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//   const connectorAsyncMdnConfigProperty: transfer.CfnConnectorPropsMixin.ConnectorAsyncMdnConfigProperty = {
//     serverIds: ['serverIds'],
//     url: 'url',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-connector-connectorasyncmdnconfig.html
//
type CfnConnectorPropsMixin_ConnectorAsyncMdnConfigProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-connector-connectorasyncmdnconfig.html#cfn-transfer-connector-connectorasyncmdnconfig-serverids
	//
	ServerIds *[]*string `field:"optional" json:"serverIds" yaml:"serverIds"`
	// URL of the server to receive the MDN response on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-connector-connectorasyncmdnconfig.html#cfn-transfer-connector-connectorasyncmdnconfig-url
	//
	Url *string `field:"optional" json:"url" yaml:"url"`
}

