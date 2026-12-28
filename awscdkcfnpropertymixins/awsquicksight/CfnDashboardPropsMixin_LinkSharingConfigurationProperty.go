package awsquicksight


// A structure that contains the configuration of a shareable link to the dashboard.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const linkSharingConfigurationProperty: quicksight.CfnDashboardPropsMixin.LinkSharingConfigurationProperty = {
//     permissions: [{
//       actions: ['actions'],
//       principal: 'principal',
//       resource: 'resource',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linksharingconfiguration.html
//
type CfnDashboardPropsMixin_LinkSharingConfigurationProperty struct {
	// A structure that contains the permissions of a shareable link.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-linksharingconfiguration.html#cfn-quicksight-dashboard-linksharingconfiguration-permissions
	//
	Permissions interface{} `field:"optional" json:"permissions" yaml:"permissions"`
}

