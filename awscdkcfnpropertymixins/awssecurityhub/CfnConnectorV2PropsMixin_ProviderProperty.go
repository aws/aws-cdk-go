package awssecurityhub


// The third-party provider detail for a service configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const providerProperty: securityhub.CfnConnectorV2PropsMixin.ProviderProperty = {
//     azure: {
//       awsConfigConnectorArn: 'awsConfigConnectorArn',
//       azureRegions: ['azureRegions'],
//       scopeConfiguration: {
//         scopeType: 'scopeType',
//         scopeValues: ['scopeValues'],
//       },
//     },
//     gcp: {
//       awsConfigConnectorArn: 'awsConfigConnectorArn',
//       gcpRegions: ['gcpRegions'],
//       scopeConfiguration: {
//         scopeType: 'scopeType',
//         scopeValues: ['scopeValues'],
//       },
//     },
//     jiraCloud: {
//       projectKey: 'projectKey',
//     },
//     serviceNow: {
//       instanceName: 'instanceName',
//       secretArn: 'secretArn',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html
//
type CfnConnectorV2PropsMixin_ProviderProperty struct {
	// The configuration settings required to establish an integration between AWS Security Hub and Azure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
	// The configuration settings required to establish an integration between AWS Security Hub and GCP.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-gcp
	//
	Gcp interface{} `field:"optional" json:"gcp" yaml:"gcp"`
	// Details about a Jira Cloud integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-jiracloud
	//
	JiraCloud interface{} `field:"optional" json:"jiraCloud" yaml:"jiraCloud"`
	// Details about a ServiceNow ITSM integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-servicenow
	//
	ServiceNow interface{} `field:"optional" json:"serviceNow" yaml:"serviceNow"`
}

