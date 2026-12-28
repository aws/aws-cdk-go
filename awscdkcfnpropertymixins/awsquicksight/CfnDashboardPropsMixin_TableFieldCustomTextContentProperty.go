package awsquicksight


// The custom text content (value, font configuration) for the table link content configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableFieldCustomTextContentProperty: quicksight.CfnDashboardPropsMixin.TableFieldCustomTextContentProperty = {
//     fontConfiguration: {
//       fontColor: 'fontColor',
//       fontDecoration: 'fontDecoration',
//       fontFamily: 'fontFamily',
//       fontSize: {
//         absolute: 'absolute',
//         relative: 'relative',
//       },
//       fontStyle: 'fontStyle',
//       fontWeight: {
//         name: 'name',
//       },
//     },
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldcustomtextcontent.html
//
type CfnDashboardPropsMixin_TableFieldCustomTextContentProperty struct {
	// The font configuration of the custom text content for the table URL link content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldcustomtextcontent.html#cfn-quicksight-dashboard-tablefieldcustomtextcontent-fontconfiguration
	//
	FontConfiguration interface{} `field:"optional" json:"fontConfiguration" yaml:"fontConfiguration"`
	// The string value of the custom text content for the table URL link content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tablefieldcustomtextcontent.html#cfn-quicksight-dashboard-tablefieldcustomtextcontent-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

