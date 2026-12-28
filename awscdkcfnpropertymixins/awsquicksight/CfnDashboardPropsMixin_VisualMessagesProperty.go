package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualMessagesProperty: quicksight.CfnDashboardPropsMixin.VisualMessagesProperty = {
//     noDataMessage: {
//       description: 'description',
//       descriptionVisibility: 'descriptionVisibility',
//       enabled: false,
//       linkText: 'linkText',
//       linkUrl: 'linkUrl',
//       linkVisibility: 'linkVisibility',
//       title: 'title',
//       titleVisibility: 'titleVisibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualmessages.html
//
type CfnDashboardPropsMixin_VisualMessagesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualmessages.html#cfn-quicksight-dashboard-visualmessages-nodatamessage
	//
	NoDataMessage interface{} `field:"optional" json:"noDataMessage" yaml:"noDataMessage"`
}

