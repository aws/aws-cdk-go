package awsquicksight


// Dashboard source entity.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dashboardSourceEntityProperty: quicksight.CfnDashboardPropsMixin.DashboardSourceEntityProperty = {
//     sourceTemplate: {
//       arn: 'arn',
//       dataSetReferences: [{
//         dataSetArn: 'dataSetArn',
//         dataSetPlaceholder: 'dataSetPlaceholder',
//       }],
//       topicReferences: [{
//         topicArn: 'topicArn',
//         topicPlaceholder: 'topicPlaceholder',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourceentity.html
//
type CfnDashboardPropsMixin_DashboardSourceEntityProperty struct {
	// Source template.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourceentity.html#cfn-quicksight-dashboard-dashboardsourceentity-sourcetemplate
	//
	SourceTemplate interface{} `field:"optional" json:"sourceTemplate" yaml:"sourceTemplate"`
}

