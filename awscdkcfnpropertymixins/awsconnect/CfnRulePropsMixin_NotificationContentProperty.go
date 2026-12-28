package awsconnect


// A map of localized notification content where keys are locale codes and values are the notification text in that locale.
//
// Each localized string can be 0-500 visible characters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   notificationContentProperty := &NotificationContentProperty{
//   	DeDe: jsii.String("deDe"),
//   	EnUs: jsii.String("enUs"),
//   	EsEs: jsii.String("esEs"),
//   	FrFr: jsii.String("frFr"),
//   	IdId: jsii.String("idId"),
//   	ItIt: jsii.String("itIt"),
//   	JaJp: jsii.String("jaJp"),
//   	KoKr: jsii.String("koKr"),
//   	PtBr: jsii.String("ptBr"),
//   	ZhCn: jsii.String("zhCn"),
//   	ZhTw: jsii.String("zhTw"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html
//
type CfnRulePropsMixin_NotificationContentProperty struct {
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-dede
	//
	DeDe *string `field:"optional" json:"deDe" yaml:"deDe"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-enus
	//
	EnUs *string `field:"optional" json:"enUs" yaml:"enUs"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-eses
	//
	EsEs *string `field:"optional" json:"esEs" yaml:"esEs"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-frfr
	//
	FrFr *string `field:"optional" json:"frFr" yaml:"frFr"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-idid
	//
	IdId *string `field:"optional" json:"idId" yaml:"idId"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-itit
	//
	ItIt *string `field:"optional" json:"itIt" yaml:"itIt"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-jajp
	//
	JaJp *string `field:"optional" json:"jaJp" yaml:"jaJp"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-kokr
	//
	KoKr *string `field:"optional" json:"koKr" yaml:"koKr"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-ptbr
	//
	PtBr *string `field:"optional" json:"ptBr" yaml:"ptBr"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-zhcn
	//
	ZhCn *string `field:"optional" json:"zhCn" yaml:"zhCn"`
	// Localized notification content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connect-rule-notificationcontent.html#cfn-connect-rule-notificationcontent-zhtw
	//
	ZhTw *string `field:"optional" json:"zhTw" yaml:"zhTw"`
}

