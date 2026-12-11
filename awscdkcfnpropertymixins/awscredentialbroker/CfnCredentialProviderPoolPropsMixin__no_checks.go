//go:build no_runtime_type_checking

package awscredentialbroker

// Building without runtime type checking enabled, so all the below just return nil

func (c *jsiiProxy_CfnCredentialProviderPoolPropsMixin) validateApplyToParameters(construct constructs.IConstruct) error {
	return nil
}

func (c *jsiiProxy_CfnCredentialProviderPoolPropsMixin) validateSupportsParameters(construct constructs.IConstruct) error {
	return nil
}

func validateCfnCredentialProviderPoolPropsMixin_IsMixinParameters(x interface{}) error {
	return nil
}

func validateNewCfnCredentialProviderPoolPropsMixinParameters(props *CfnCredentialProviderPoolMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) error {
	return nil
}

