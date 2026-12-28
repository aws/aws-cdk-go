package awssecurityhub


// The initial configuration settings required to establish an integration between Security Hub CSPM and Jira Cloud.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityhub as securityhub } from '@aws-cdk/cfn-property-mixins';
//   const jiraCloudProviderConfigurationProperty: securityhub.CfnConnectorV2PropsMixin.JiraCloudProviderConfigurationProperty = {
//     projectKey: 'projectKey',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-jiracloudproviderconfiguration.html
//
type CfnConnectorV2PropsMixin_JiraCloudProviderConfigurationProperty struct {
	// The project key for a JiraCloud instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-jiracloudproviderconfiguration.html#cfn-securityhub-connectorv2-jiracloudproviderconfiguration-projectkey
	//
	ProjectKey *string `field:"optional" json:"projectKey" yaml:"projectKey"`
}

