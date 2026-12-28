package awsquicksight


// An array of analysis level configurations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const assetOptionsProperty: quicksight.CfnDashboardPropsMixin.AssetOptionsProperty = {
//     customActionDefaults: {
//       highlightOperation: {
//         trigger: 'trigger',
//       },
//     },
//     excludedDataSetArns: ['excludedDataSetArns'],
//     qBusinessInsightsStatus: 'qBusinessInsightsStatus',
//     timezone: 'timezone',
//     visualMessages: {
//       noDataMessage: {
//         description: 'description',
//         descriptionVisibility: 'descriptionVisibility',
//         enabled: false,
//         linkText: 'linkText',
//         linkUrl: 'linkUrl',
//         linkVisibility: 'linkVisibility',
//         title: 'title',
//         titleVisibility: 'titleVisibility',
//       },
//     },
//     weekStart: 'weekStart',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html
//
type CfnDashboardPropsMixin_AssetOptionsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-customactiondefaults
	//
	CustomActionDefaults interface{} `field:"optional" json:"customActionDefaults" yaml:"customActionDefaults"`
	// A list of dataset ARNS to exclude from Dashboard Q&A.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-excludeddatasetarns
	//
	ExcludedDataSetArns *[]*string `field:"optional" json:"excludedDataSetArns" yaml:"excludedDataSetArns"`
	// Determines whether insight summaries from Amazon Q Business are allowed in Dashboard Q&A.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-qbusinessinsightsstatus
	//
	QBusinessInsightsStatus *string `field:"optional" json:"qBusinessInsightsStatus" yaml:"qBusinessInsightsStatus"`
	// Determines the timezone for the analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-timezone
	//
	Timezone *string `field:"optional" json:"timezone" yaml:"timezone"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-visualmessages
	//
	VisualMessages interface{} `field:"optional" json:"visualMessages" yaml:"visualMessages"`
	// Determines the week start day for an analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-assetoptions.html#cfn-quicksight-dashboard-assetoptions-weekstart
	//
	WeekStart *string `field:"optional" json:"weekStart" yaml:"weekStart"`
}

