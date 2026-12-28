package awsquicksight


// Dashboard source template.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dashboardSourceTemplateProperty: quicksight.CfnDashboardPropsMixin.DashboardSourceTemplateProperty = {
//     arn: 'arn',
//     dataSetReferences: [{
//       dataSetArn: 'dataSetArn',
//       dataSetPlaceholder: 'dataSetPlaceholder',
//     }],
//     topicReferences: [{
//       topicArn: 'topicArn',
//       topicPlaceholder: 'topicPlaceholder',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourcetemplate.html
//
type CfnDashboardPropsMixin_DashboardSourceTemplateProperty struct {
	// The Amazon Resource Name (ARN) of the resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourcetemplate.html#cfn-quicksight-dashboard-dashboardsourcetemplate-arn
	//
	Arn interface{} `field:"optional" json:"arn" yaml:"arn"`
	// Dataset references.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourcetemplate.html#cfn-quicksight-dashboard-dashboardsourcetemplate-datasetreferences
	//
	DataSetReferences interface{} `field:"optional" json:"dataSetReferences" yaml:"dataSetReferences"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-dashboardsourcetemplate.html#cfn-quicksight-dashboard-dashboardsourcetemplate-topicreferences
	//
	TopicReferences interface{} `field:"optional" json:"topicReferences" yaml:"topicReferences"`
}

