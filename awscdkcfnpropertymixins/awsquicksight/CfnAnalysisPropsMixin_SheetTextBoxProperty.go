package awsquicksight


// A text box.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetTextBoxProperty: quicksight.CfnAnalysisPropsMixin.SheetTextBoxProperty = {
//     content: 'content',
//     sheetTextBoxId: 'sheetTextBoxId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sheettextbox.html
//
type CfnAnalysisPropsMixin_SheetTextBoxProperty struct {
	// The content that is displayed in the text box.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sheettextbox.html#cfn-quicksight-analysis-sheettextbox-content
	//
	Content *string `field:"optional" json:"content" yaml:"content"`
	// The unique identifier for a text box.
	//
	// This identifier must be unique within the context of a dashboard, template, or analysis. Two dashboards, analyses, or templates can have text boxes that share identifiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-sheettextbox.html#cfn-quicksight-analysis-sheettextbox-sheettextboxid
	//
	SheetTextBoxId *string `field:"optional" json:"sheetTextBoxId" yaml:"sheetTextBoxId"`
}

