package awsssm


// The configuration for the cloud connector.
//
// Exactly one of AzureConfiguration or GcpConfiguration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   const cloudConnectorConfigurationProperty: ssm.CfnCloudConnectorPropsMixin.CloudConnectorConfigurationProperty = {
//     azureConfiguration: {
//       applicationDisplayName: 'applicationDisplayName',
//       applicationId: 'applicationId',
//       targets: {
//         subscriptions: [{
//           displayName: 'displayName',
//           id: 'id',
//         }],
//       },
//       tenantDisplayName: 'tenantDisplayName',
//       tenantId: 'tenantId',
//     },
//     gcpConfiguration: {
//       organizationId: 'organizationId',
//       serviceAccountEmail: 'serviceAccountEmail',
//       targets: {
//         projects: [{
//           projectDisplayName: 'projectDisplayName',
//           projectId: 'projectId',
//         }],
//       },
//       workloadIdentityPoolProvider: 'workloadIdentityPoolProvider',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-cloudconnectorconfiguration.html
//
type CfnCloudConnectorPropsMixin_CloudConnectorConfigurationProperty struct {
	// Configuration for connecting to Azure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-cloudconnectorconfiguration.html#cfn-ssm-cloudconnector-cloudconnectorconfiguration-azureconfiguration
	//
	AzureConfiguration interface{} `field:"optional" json:"azureConfiguration" yaml:"azureConfiguration"`
	// Configuration for connecting to Google Cloud.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-ssm-cloudconnector-cloudconnectorconfiguration.html#cfn-ssm-cloudconnector-cloudconnectorconfiguration-gcpconfiguration
	//
	GcpConfiguration interface{} `field:"optional" json:"gcpConfiguration" yaml:"gcpConfiguration"`
}

