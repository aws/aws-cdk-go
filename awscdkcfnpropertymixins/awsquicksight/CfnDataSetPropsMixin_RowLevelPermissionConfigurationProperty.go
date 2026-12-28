package awsquicksight


// Configuration for row level security.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//
//   declare const tagRuleConfigurations: any;
//   const rowLevelPermissionConfigurationProperty: quicksight.CfnDataSetPropsMixin.RowLevelPermissionConfigurationProperty = {
//     rowLevelPermissionDataSet: {
//       arn: 'arn',
//       formatVersion: 'formatVersion',
//       namespace: 'namespace',
//       permissionPolicy: 'permissionPolicy',
//       status: 'status',
//     },
//     tagConfiguration: {
//       status: 'status',
//       tagRuleConfigurations: tagRuleConfigurations,
//       tagRules: [{
//         columnName: 'columnName',
//         matchAllValue: 'matchAllValue',
//         tagKey: 'tagKey',
//         tagMultiValueDelimiter: 'tagMultiValueDelimiter',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-rowlevelpermissionconfiguration.html
//
type CfnDataSetPropsMixin_RowLevelPermissionConfigurationProperty struct {
	// <p>Information about a dataset that contains permissions for row-level security (RLS).
	//
	// The permissions dataset maps fields to users or groups. For more information, see
	//             <a href="https://docs.aws.amazon.com/quicksight/latest/user/restrict-access-to-a-data-set-using-row-level-security.html">Using Row-Level Security (RLS) to Restrict Access to a Dataset</a> in the <i>Amazon QuickSight User
	//                 Guide</i>.</p>
	//          <p>The option to deny permissions by setting <code>PermissionPolicy</code> to <code>DENY_ACCESS</code> is
	//             not supported for new RLS datasets.</p>
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-rowlevelpermissionconfiguration.html#cfn-quicksight-dataset-rowlevelpermissionconfiguration-rowlevelpermissiondataset
	//
	RowLevelPermissionDataSet interface{} `field:"optional" json:"rowLevelPermissionDataSet" yaml:"rowLevelPermissionDataSet"`
	// <p>The configuration of tags on a dataset to set row-level security.
	//
	// </p>.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-rowlevelpermissionconfiguration.html#cfn-quicksight-dataset-rowlevelpermissionconfiguration-tagconfiguration
	//
	TagConfiguration interface{} `field:"optional" json:"tagConfiguration" yaml:"tagConfiguration"`
}

