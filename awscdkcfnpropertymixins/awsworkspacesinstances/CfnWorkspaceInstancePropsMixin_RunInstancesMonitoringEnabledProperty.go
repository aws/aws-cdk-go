package awsworkspacesinstances


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesinstances as workspacesinstances } from '@aws-cdk/cfn-property-mixins';
//   const runInstancesMonitoringEnabledProperty: workspacesinstances.CfnWorkspaceInstancePropsMixin.RunInstancesMonitoringEnabledProperty = {
//     enabled: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-runinstancesmonitoringenabled.html
//
type CfnWorkspaceInstancePropsMixin_RunInstancesMonitoringEnabledProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-runinstancesmonitoringenabled.html#cfn-workspacesinstances-workspaceinstance-runinstancesmonitoringenabled-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

